package handler

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"log"
	"mime"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/smithy-go"
	smithyhttp "github.com/aws/smithy-go/transport/http"
	"github.com/google/uuid"
	"github.com/jmoiron/sqlx"
	"github.com/labstack/echo/v4"
)

const (
	// MaxFileUploadBytes は 1 ファイルあたりのアップロード上限（30 MiB）。
	MaxFileUploadBytes int64 = 30 << 20
	// maxMultipartOverheadBytes は multipart/form-data のヘッダーや境界に許容する追加サイズ。
	maxMultipartOverheadBytes int64 = 1 << 20
	maxFileNameLength               = 255
	maxFileMIMELength               = 255
	fileDownloadCacheControl        = "private, max-age=86400"
	fileStorageDeleteTimeout        = 10 * time.Second
)

var ErrFileObjectNotFound = errors.New("file object not found")

// FileStorage はファイル本体の保存先を抽象化する。
type FileStorage interface {
	Put(ctx context.Context, key string, body io.Reader, size int64, contentType string) error
	Open(ctx context.Context, key string) (io.ReadCloser, error)
	Delete(ctx context.Context, key string) error
}

// R2FileStorageConfig は Cloudflare R2（S3 互換 API）の接続設定。
type R2FileStorageConfig struct {
	Endpoint        string
	Bucket          string
	AccessKeyID     string
	SecretAccessKey string
	HTTPClient      *http.Client
}

// R2FileStorage は Cloudflare R2 にファイル本体を保存する。
type R2FileStorage struct {
	client *s3.Client
	bucket string
}

func NewR2FileStorage(cfg R2FileStorageConfig) (*R2FileStorage, error) {
	endpoint := strings.TrimRight(strings.TrimSpace(cfg.Endpoint), "/")
	bucket := strings.TrimSpace(cfg.Bucket)
	accessKeyID := strings.TrimSpace(cfg.AccessKeyID)
	secretAccessKey := strings.TrimSpace(cfg.SecretAccessKey)
	if endpoint == "" || bucket == "" || accessKeyID == "" || secretAccessKey == "" {
		return nil, errors.New("R2 endpoint, bucket, access key ID, and secret access key are required")
	}

	opts := s3.Options{
		Region:                     "auto",
		BaseEndpoint:               aws.String(endpoint),
		UsePathStyle:               true,
		Credentials:                credentials.NewStaticCredentialsProvider(accessKeyID, secretAccessKey, ""),
		RequestChecksumCalculation: aws.RequestChecksumCalculationWhenRequired,
		ResponseChecksumValidation: aws.ResponseChecksumValidationWhenRequired,
	}
	if cfg.HTTPClient != nil {
		opts.HTTPClient = cfg.HTTPClient
	} else {
		transport := http.DefaultTransport.(*http.Transport).Clone()
		transport.ResponseHeaderTimeout = 30 * time.Second
		opts.HTTPClient = &http.Client{Transport: transport}
	}
	return &R2FileStorage{
		client: s3.New(opts),
		bucket: bucket,
	}, nil
}

func (s *R2FileStorage) Put(ctx context.Context, key string, body io.Reader, size int64, contentType string) error {
	if !isValidStorageKey(key) {
		return fmt.Errorf("invalid storage key: %q", key)
	}
	_, err := s.client.PutObject(ctx, &s3.PutObjectInput{
		Bucket:        aws.String(s.bucket),
		Key:           aws.String(key),
		Body:          body,
		ContentLength: aws.Int64(size),
		ContentType:   aws.String(contentType),
	})
	return err
}

func (s *R2FileStorage) Open(ctx context.Context, key string) (io.ReadCloser, error) {
	if !isValidStorageKey(key) {
		return nil, ErrFileObjectNotFound
	}
	out, err := s.client.GetObject(ctx, &s3.GetObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})
	if err != nil {
		if isS3NotFound(err) {
			return nil, ErrFileObjectNotFound
		}
		return nil, err
	}
	return out.Body, nil
}

func (s *R2FileStorage) Delete(ctx context.Context, key string) error {
	if !isValidStorageKey(key) {
		return nil
	}
	_, err := s.client.DeleteObject(ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(s.bucket),
		Key:    aws.String(key),
	})
	if isS3NotFound(err) {
		return nil
	}
	return err
}

func isS3NotFound(err error) bool {
	if err == nil {
		return false
	}
	var apiErr smithy.APIError
	if errors.As(err, &apiErr) {
		switch apiErr.ErrorCode() {
		case "NoSuchKey", "NotFound":
			return true
		}
	}
	var respErr *smithyhttp.ResponseError
	if errors.As(err, &respErr) && respErr.HTTPStatusCode() == http.StatusNotFound {
		return true
	}
	return false
}

// LocalFileStorage はローカルディレクトリにファイル本体を保存する（開発・テスト用）。
type LocalFileStorage struct {
	dir string
}

func NewLocalFileStorage(dir string) (*LocalFileStorage, error) {
	cleaned := strings.TrimSpace(dir)
	if cleaned == "" {
		return nil, errors.New("local file storage directory is required")
	}
	if err := os.MkdirAll(cleaned, 0o750); err != nil {
		return nil, fmt.Errorf("create local file storage directory: %w", err)
	}
	return &LocalFileStorage{dir: cleaned}, nil
}

func (s *LocalFileStorage) Put(_ context.Context, key string, body io.Reader, _ int64, _ string) error {
	if !isValidStorageKey(key) {
		return fmt.Errorf("invalid storage key: %q", key)
	}
	tmp, err := os.CreateTemp(s.dir, ".upload-*")
	if err != nil {
		return err
	}
	tmpPath := tmp.Name()
	cleanup := true
	defer func() {
		_ = tmp.Close()
		if cleanup {
			_ = os.Remove(tmpPath)
		}
	}()

	if _, err := io.Copy(tmp, body); err != nil {
		return err
	}
	if err := tmp.Close(); err != nil {
		return err
	}
	if err := os.Rename(tmpPath, filepath.Join(s.dir, key)); err != nil {
		return err
	}
	cleanup = false
	return nil
}

func (s *LocalFileStorage) Open(_ context.Context, key string) (io.ReadCloser, error) {
	if !isValidStorageKey(key) {
		return nil, ErrFileObjectNotFound
	}
	f, err := os.Open(filepath.Join(s.dir, key))
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			return nil, ErrFileObjectNotFound
		}
		return nil, err
	}
	return f, nil
}

func (s *LocalFileStorage) Delete(_ context.Context, key string) error {
	if !isValidStorageKey(key) {
		return nil
	}
	err := os.Remove(filepath.Join(s.dir, key))
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

func isValidStorageKey(key string) bool {
	return uuidPattern.MatchString(key) && strings.ToLower(key) == key
}

type fileRow struct {
	ID          string    `db:"id"`
	UploaderID  string    `db:"uploader_id"`
	DisplayName string    `db:"display_name"`
	Name        string    `db:"name"`
	MIME        string    `db:"mime"`
	Size        int64     `db:"size"`
	CreatedAt   time.Time `db:"created_at"`
}

func (f fileRow) meta(viewerID string) FileMeta {
	return FileMeta{
		ID:        f.ID,
		Name:      f.Name,
		MIME:      f.MIME,
		Size:      f.Size,
		Uploader:  MemberProfile{DisplayName: f.DisplayName, TraqID: f.UploaderID},
		CreatedAt: formatTimestamp(f.CreatedAt),
		Permissions: FilePermissions{
			CanDelete: f.UploaderID == viewerID,
		},
	}
}

func parseFileID(c echo.Context) (string, error) {
	raw := c.Param("fileId")
	if !uuidPattern.MatchString(raw) {
		return "", badRequest("fileId must be a hyphenated 36-character UUID")
	}
	return strings.ToLower(raw), nil
}

func sanitizeFileName(raw string) (string, error) {
	if !utf8.ValidString(raw) {
		return "", badRequest("file name must be valid UTF-8")
	}
	// Windows 形式と POSIX 形式のパス区切りを両方取り除いてファイル名本体だけ残す。
	cleaned := raw
	if idx := strings.LastIndexAny(cleaned, `/\`); idx >= 0 {
		cleaned = cleaned[idx+1:]
	}
	var b strings.Builder
	for _, r := range cleaned {
		if r < 0x20 || r == 0x7f || unicode.Is(unicode.Cc, r) {
			continue
		}
		b.WriteRune(r)
	}
	name := strings.TrimSpace(b.String())
	if name == "" || name == "." || name == ".." {
		return "", badRequest("file name must not be empty")
	}
	if utf8.RuneCountInString(name) > maxFileNameLength {
		return "", badRequest("file name must be at most " + strconv.Itoa(maxFileNameLength) + " characters")
	}
	return name, nil
}

func normalizeMediaType(raw string) string {
	mediaType, _, err := mime.ParseMediaType(raw)
	if err != nil {
		return ""
	}
	mediaType = strings.ToLower(strings.TrimSpace(mediaType))
	if mediaType == "" || !strings.Contains(mediaType, "/") || len(mediaType) > maxFileMIMELength {
		return ""
	}
	for i := 0; i < len(mediaType); i++ {
		if mediaType[i] > 0x7f {
			return ""
		}
	}
	return mediaType
}

func detectFileMIME(headerContentType, fileName string, sniff []byte) string {
	if mt := normalizeMediaType(headerContentType); mt != "" && mt != "application/octet-stream" {
		return mt
	}
	if ext := filepath.Ext(fileName); ext != "" {
		if mt := normalizeMediaType(mime.TypeByExtension(ext)); mt != "" {
			return mt
		}
	}
	if len(sniff) > 0 {
		if mt := normalizeMediaType(http.DetectContentType(sniff)); mt != "" {
			return mt
		}
	}
	return "application/octet-stream"
}

func formatAttachmentDisposition(fileName string) string {
	disposition := mime.FormatMediaType("attachment", map[string]string{"filename": fileName})
	if disposition == "" {
		return "attachment"
	}
	return disposition
}

// UploadFile は POST /api/files。ファイルをアップロードし、メタデータを返す。
func (h *Handler) UploadFile(c echo.Context) error {
	if h.fileStorage == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "File storage is unavailable")
	}

	mediaType, _, err := mime.ParseMediaType(c.Request().Header.Get(echo.HeaderContentType))
	if err != nil || mediaType != "multipart/form-data" {
		return badRequest("Content-Type must be multipart/form-data")
	}

	c.Request().Body = http.MaxBytesReader(c.Response().Writer, c.Request().Body, MaxFileUploadBytes+maxMultipartOverheadBytes)
	mr, err := c.Request().MultipartReader()
	if err != nil {
		return badRequest("Invalid multipart form data")
	}

	var (
		fileSeen   bool
		fileName   string
		fileMIME   string
		fileSize   int64
		tmpFile    *os.File
		tmpPath    string
	)
	defer func() {
		if tmpFile != nil {
			_ = tmpFile.Close()
		}
		if tmpPath != "" {
			_ = os.Remove(tmpPath)
		}
	}()

	for {
		part, err := mr.NextPart()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			var maxBytesErr *http.MaxBytesError
			if errors.As(err, &maxBytesErr) {
				return echo.NewHTTPError(http.StatusRequestEntityTooLarge, "File size exceeds the 30 MiB limit")
			}
			return badRequest("Invalid multipart form data")
		}

		fieldName := part.FormName()
		if fieldName != "file" {
			_ = part.Close()
			return badRequest("Multipart form has an unknown field: " + fieldName)
		}
		if fileSeen {
			_ = part.Close()
			return badRequest("file must be specified once")
		}
		fileSeen = true

		fileName, err = sanitizeFileName(part.FileName())
		if err != nil {
			_ = part.Close()
			return err
		}

		tmpFile, err = os.CreateTemp("", "qa-upload-*")
		if err != nil {
			_ = part.Close()
			return err
		}
		tmpPath = tmpFile.Name()

		var sniff [512]byte
		sniffLen := 0
		buf := make([]byte, 32*1024)
		limited := io.LimitReader(part, MaxFileUploadBytes+1)
		for {
			n, readErr := limited.Read(buf)
			if n > 0 {
				if sniffLen < len(sniff) {
					copied := copy(sniff[sniffLen:], buf[:n])
					sniffLen += copied
				}
				fileSize += int64(n)
				if fileSize > MaxFileUploadBytes {
					_ = part.Close()
					return echo.NewHTTPError(http.StatusRequestEntityTooLarge, "File size exceeds the 30 MiB limit")
				}
				if _, writeErr := tmpFile.Write(buf[:n]); writeErr != nil {
					_ = part.Close()
					return writeErr
				}
			}
			if errors.Is(readErr, io.EOF) {
				break
			}
			if readErr != nil {
				_ = part.Close()
				var maxBytesErr *http.MaxBytesError
				if errors.As(readErr, &maxBytesErr) {
					return echo.NewHTTPError(http.StatusRequestEntityTooLarge, "File size exceeds the 30 MiB limit")
				}
				return badRequest("Failed to read uploaded file")
			}
		}

		headerCT := part.Header.Get(echo.HeaderContentType)
		_ = part.Close()

		if fileSize == 0 {
			return badRequest("file must not be empty")
		}
		fileMIME = detectFileMIME(headerCT, fileName, sniff[:sniffLen])
	}

	if !fileSeen || tmpFile == nil {
		return badRequest("file is required")
	}

	if _, err := tmpFile.Seek(0, io.SeekStart); err != nil {
		return err
	}

	ctx := c.Request().Context()
	memberID := currentMember(c).traqID
	fileID := uuid.NewString()

	if err := h.fileStorage.Put(ctx, fileID, tmpFile, fileSize, fileMIME); err != nil {
		log.Printf("files: failed to store file %s: %v", fileID, err)
		return echo.NewHTTPError(http.StatusServiceUnavailable, "File storage is unavailable")
	}

	var row fileRow
	err = h.inTransaction(ctx, nil, func(tx *sqlx.Tx) error {
		now, err := dbNow(ctx, tx)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx,
			`INSERT INTO qa_files (id, uploader_id, name, mime, size, created_at) VALUES (?, ?, ?, ?, ?, ?)`,
			fileID, memberID, fileName, fileMIME, fileSize, now,
		); err != nil {
			return err
		}
		var displayName string
		if err := tx.GetContext(ctx, &displayName, `SELECT display_name FROM qa_profiles WHERE traq_id = ?`, memberID); err != nil {
			if !errors.Is(err, sql.ErrNoRows) {
				return err
			}
			displayName = memberID
		}
		row = fileRow{
			ID:          fileID,
			UploaderID:  memberID,
			DisplayName: displayName,
			Name:        fileName,
			MIME:        fileMIME,
			Size:        fileSize,
			CreatedAt:   now,
		}
		return nil
	})
	if err != nil {
		cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), fileStorageDeleteTimeout)
		defer cancel()
		if delErr := h.fileStorage.Delete(cleanupCtx, fileID); delErr != nil {
			log.Printf("files: failed to clean up object %s after db error: %v", fileID, delErr)
		}
		return err
	}

	return c.JSON(http.StatusCreated, row.meta(memberID))
}

// GetFileMeta は GET /api/files/:fileId/meta。ファイルのメタデータを返す。
func (h *Handler) GetFileMeta(c echo.Context) error {
	fileID, err := parseFileID(c)
	if err != nil {
		return err
	}
	if h.fileStorage == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "File storage is unavailable")
	}

	ctx := c.Request().Context()
	viewerID := currentMember(c).traqID
	var row fileRow
	err = h.inTransaction(ctx, readSnapshot, func(tx *sqlx.Tx) error {
		err := tx.GetContext(ctx, &row, `
			SELECT f.id, f.uploader_id, COALESCE(p.display_name, f.uploader_id) AS display_name,
				f.name, f.mime, f.size, f.created_at
			FROM qa_files f
			LEFT JOIN qa_profiles p ON p.traq_id = f.uploader_id
			WHERE f.id = ?`, fileID)
		return notFoundIfNoRows(err, "File not found")
	})
	if err != nil {
		return err
	}
	return c.JSON(http.StatusOK, row.meta(viewerID))
}

// GetFile は GET /api/files/:fileId。ファイル本体をストレージから中継配信する。
func (h *Handler) GetFile(c echo.Context) error {
	fileID, err := parseFileID(c)
	if err != nil {
		return err
	}
	if h.fileStorage == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "File storage is unavailable")
	}

	ctx := c.Request().Context()
	var row struct {
		Name string `db:"name"`
		MIME string `db:"mime"`
		Size int64  `db:"size"`
	}
	err = h.inTransaction(ctx, readSnapshot, func(tx *sqlx.Tx) error {
		err := tx.GetContext(ctx, &row, `SELECT name, mime, size FROM qa_files WHERE id = ?`, fileID)
		return notFoundIfNoRows(err, "File not found")
	})
	if err != nil {
		return err
	}

	rc, err := h.fileStorage.Open(ctx, fileID)
	if err != nil {
		if errors.Is(err, ErrFileObjectNotFound) {
			return echo.NewHTTPError(http.StatusNotFound, "File not found")
		}
		log.Printf("files: failed to open file %s: %v", fileID, err)
		return echo.NewHTTPError(http.StatusServiceUnavailable, "File storage is unavailable")
	}
	defer rc.Close()

	headers := c.Response().Header()
	headers.Set(echo.HeaderContentType, row.MIME)
	headers.Set(echo.HeaderContentLength, strconv.FormatInt(row.Size, 10))
	headers.Set(echo.HeaderContentDisposition, formatAttachmentDisposition(row.Name))
	headers.Set(echo.HeaderCacheControl, fileDownloadCacheControl)
	headers.Set("X-Content-Type-Options", "nosniff")
	headers.Set("Content-Security-Policy", "default-src 'none'; sandbox")

	c.Response().WriteHeader(http.StatusOK)
	_, err = io.Copy(c.Response().Writer, rc)
	return err
}

// DeleteFile は DELETE /api/files/:fileId。アップロード本人のみファイルを削除できる。
func (h *Handler) DeleteFile(c echo.Context) error {
	fileID, err := parseFileID(c)
	if err != nil {
		return err
	}
	if h.fileStorage == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "File storage is unavailable")
	}

	ctx := c.Request().Context()
	memberID := currentMember(c).traqID
	err = h.inTransaction(ctx, nil, func(tx *sqlx.Tx) error {
		var uploaderID string
		if err := tx.GetContext(ctx, &uploaderID, `SELECT uploader_id FROM qa_files WHERE id = ? FOR UPDATE`, fileID); err != nil {
			return notFoundIfNoRows(err, "File not found")
		}
		if uploaderID != memberID {
			return echo.NewHTTPError(http.StatusForbidden, "Only the uploader can delete this file")
		}
		if _, err := tx.ExecContext(ctx, `DELETE FROM qa_files WHERE id = ?`, fileID); err != nil {
			return err
		}
		deleteCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), fileStorageDeleteTimeout)
		defer cancel()
		if err := h.fileStorage.Delete(deleteCtx, fileID); err != nil {
			log.Printf("files: failed to delete file %s: %v", fileID, err)
			return echo.NewHTTPError(http.StatusServiceUnavailable, "File storage is unavailable")
		}
		return nil
	})
	if err != nil {
		return err
	}
	return c.NoContent(http.StatusNoContent)
}
