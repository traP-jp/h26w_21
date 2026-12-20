package handler_test

import (
	"bytes"
	"context"
	"errors"
	"io"
	"mime"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"net/textproto"
	"os"
	"strconv"
	"strings"
	"sync"
	"testing"

	"github.com/jmoiron/sqlx"
	"github.com/labstack/echo/v4"

	"github.com/traP-jp/h26w_21/server/handler"
)

func testRouterWithFiles(t *testing.T, db *sqlx.DB, storage handler.FileStorage) *echo.Echo {
	t.Helper()
	e := echo.New()
	h := handler.New(db).WithFileStorage(storage)
	e.Use(h.RequireMember)
	h.RegisterRoutes(e)
	e.GET("/*", func(c echo.Context) error { return c.String(http.StatusOK, "index.html") })
	return e
}

func newLocalTestStorage(t *testing.T) *handler.LocalFileStorage {
	t.Helper()
	storage, err := handler.NewLocalFileStorage(t.TempDir())
	if err != nil {
		t.Fatalf("new local file storage: %v", err)
	}
	return storage
}

func multipartUploadRequest(t *testing.T, member, fieldName, fileName, contentType string, data []byte) *http.Request {
	t.Helper()
	var buf bytes.Buffer
	mw := multipart.NewWriter(&buf)
	if fieldName != "" {
		header := make(textproto.MIMEHeader)
		disposition := mime.FormatMediaType("form-data", map[string]string{
			"name":     fieldName,
			"filename": fileName,
		})
		header.Set("Content-Disposition", disposition)
		if contentType != "" {
			header.Set("Content-Type", contentType)
		}
		part, err := mw.CreatePart(header)
		if err != nil {
			t.Fatalf("create multipart part: %v", err)
		}
		if _, err := part.Write(data); err != nil {
			t.Fatalf("write multipart part: %v", err)
		}
	}
	if err := mw.Close(); err != nil {
		t.Fatalf("close multipart writer: %v", err)
	}
	req := httptest.NewRequest(http.MethodPost, "/api/files", &buf)
	req.Header.Set(echo.HeaderContentType, mw.FormDataContentType())
	if member != "" {
		req.Header.Set(handler.HeaderForwardedUser, member)
	}
	return req
}

func uploadFileHelper(t *testing.T, e *echo.Echo, member, fileName, contentType string, data []byte) handler.FileMeta {
	t.Helper()
	req := multipartUploadRequest(t, member, "file", fileName, contentType, data)
	res := httptest.NewRecorder()
	e.ServeHTTP(res, req)
	if res.Code != http.StatusCreated {
		t.Fatalf("POST /api/files returned %d, want 201: %s", res.Code, res.Body)
	}
	return decodeResponse[handler.FileMeta](t, res)
}

func TestFilesUploadGetMetaDownloadAndDelete(t *testing.T) {
	db, _ := startTestDatabase(t)
	storage := newLocalTestStorage(t)
	e := testRouterWithFiles(t, db, storage)

	// alice の表示名を設定して uploader に反映されることを確認する。
	apiRequest(t, e, http.MethodPatch, "/api/me", alice, `{"displayName":"Alice"}`, http.StatusOK)

	payload := []byte("<svg xmlns=\"http://www.w3.org/2000/svg\"><script>alert(1)</script></svg>")
	uploaded := uploadFileHelper(t, e, alice, "日本語 テスト.svg", "image/svg+xml", payload)

	if len(uploaded.ID) != 36 || strings.ToLower(uploaded.ID) != uploaded.ID {
		t.Fatalf("unexpected file id: %q", uploaded.ID)
	}
	if uploaded.Name != "日本語 テスト.svg" {
		t.Fatalf("name = %q, want %q", uploaded.Name, "日本語 テスト.svg")
	}
	if uploaded.MIME != "image/svg+xml" {
		t.Fatalf("mime = %q, want image/svg+xml", uploaded.MIME)
	}
	if uploaded.Size != int64(len(payload)) {
		t.Fatalf("size = %d, want %d", uploaded.Size, len(payload))
	}
	if uploaded.Uploader.TraqID != alice || uploaded.Uploader.DisplayName != "Alice" {
		t.Fatalf("uploader = %+v", uploaded.Uploader)
	}
	if uploaded.CreatedAt == "" {
		t.Fatalf("createdAt is empty")
	}
	if !uploaded.Permissions.CanDelete {
		t.Fatalf("uploader should have canDelete=true")
	}

	t.Run("meta reflects viewer permissions and uppercase UUID normalization", func(t *testing.T) {
		upperID := strings.ToUpper(uploaded.ID)

		resAlice := apiRequest(t, e, http.MethodGet, "/api/files/"+upperID+"/meta", alice, "", http.StatusOK)
		metaAlice := decodeResponse[handler.FileMeta](t, resAlice)
		if metaAlice.ID != uploaded.ID || !metaAlice.Permissions.CanDelete {
			t.Fatalf("alice meta = %+v", metaAlice)
		}

		resBob := apiRequest(t, e, http.MethodGet, "/api/files/"+uploaded.ID+"/meta", bob, "", http.StatusOK)
		metaBob := decodeResponse[handler.FileMeta](t, resBob)
		if metaBob.Permissions.CanDelete {
			t.Fatalf("bob should have canDelete=false")
		}
		if metaBob.Uploader.DisplayName != "Alice" {
			t.Fatalf("uploader displayName = %q, want Alice", metaBob.Uploader.DisplayName)
		}
	})

	t.Run("download streams file with XSS defense headers and private cache", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/api/files/"+strings.ToUpper(uploaded.ID), nil)
		req.Header.Set(handler.HeaderForwardedUser, bob)
		res := httptest.NewRecorder()
		e.ServeHTTP(res, req)
		if res.Code != http.StatusOK {
			t.Fatalf("GET /api/files/:id returned %d, want 200: %s", res.Code, res.Body)
		}
		if !bytes.Equal(res.Body.Bytes(), payload) {
			t.Fatalf("body mismatch: got %q", res.Body.String())
		}
		if got := res.Header().Get(echo.HeaderContentType); got != "image/svg+xml" {
			t.Fatalf("Content-Type = %q, want image/svg+xml", got)
		}
		if got := res.Header().Get(echo.HeaderContentLength); got != strconv.Itoa(len(payload)) {
			t.Fatalf("Content-Length = %q, want %d", got, len(payload))
		}
		if got := res.Header().Get(echo.HeaderCacheControl); got != "private, max-age=86400" {
			t.Fatalf("Cache-Control = %q, want private, max-age=86400", got)
		}
		if got := res.Header().Get("X-Content-Type-Options"); got != "nosniff" {
			t.Fatalf("X-Content-Type-Options = %q, want nosniff", got)
		}
		if got := res.Header().Get("Content-Security-Policy"); got != "default-src 'none'; sandbox" {
			t.Fatalf("Content-Security-Policy = %q", got)
		}
		disp := res.Header().Get(echo.HeaderContentDisposition)
		mediaType, params, err := mime.ParseMediaType(disp)
		if err != nil || mediaType != "attachment" || params["filename"] != "日本語 テスト.svg" {
			t.Fatalf("Content-Disposition = %q (err=%v, params=%v)", disp, err, params)
		}
	})

	t.Run("delete forbids non-uploader and allows uploader", func(t *testing.T) {
		apiRequest(t, e, http.MethodDelete, "/api/files/"+uploaded.ID, bob, "", http.StatusForbidden)
		apiRequest(t, e, http.MethodDelete, "/api/files/"+uploaded.ID, alice, "", http.StatusNoContent)

		// 削除後はメタデータ・本体・再削除すべて 404。
		apiRequest(t, e, http.MethodGet, "/api/files/"+uploaded.ID+"/meta", alice, "", http.StatusNotFound)
		apiRequest(t, e, http.MethodGet, "/api/files/"+uploaded.ID, alice, "", http.StatusNotFound)
		apiRequest(t, e, http.MethodDelete, "/api/files/"+uploaded.ID, alice, "", http.StatusNotFound)
	})
}

func TestFilesEmptyFileUploadGetMetaDownloadAndDelete(t *testing.T) {
	db, _ := startTestDatabase(t)
	storage := newLocalTestStorage(t)
	e := testRouterWithFiles(t, db, storage)

	uploaded := uploadFileHelper(t, e, alice, "empty.txt", "text/plain", nil)
	if uploaded.Name != "empty.txt" {
		t.Fatalf("name = %q, want empty.txt", uploaded.Name)
	}
	if uploaded.MIME != "text/plain" {
		t.Fatalf("mime = %q, want text/plain", uploaded.MIME)
	}
	if uploaded.Size != 0 {
		t.Fatalf("size = %d, want 0", uploaded.Size)
	}

	// 拡張子も Content-Type も手がかりがない空ファイルは application/octet-stream にフォールバックする。
	fallback := uploadFileHelper(t, e, alice, "EMPTYFILE", "", nil)
	if fallback.MIME != "application/octet-stream" {
		t.Fatalf("fallback mime = %q, want application/octet-stream", fallback.MIME)
	}
	if fallback.Size != 0 {
		t.Fatalf("fallback size = %d, want 0", fallback.Size)
	}

	resMeta := apiRequest(t, e, http.MethodGet, "/api/files/"+uploaded.ID+"/meta", alice, "", http.StatusOK)
	meta := decodeResponse[handler.FileMeta](t, resMeta)
	if meta.Size != 0 {
		t.Fatalf("meta size = %d, want 0", meta.Size)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/files/"+uploaded.ID, nil)
	req.Header.Set(handler.HeaderForwardedUser, bob)
	res := httptest.NewRecorder()
	e.ServeHTTP(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("GET empty file returned %d, want 200: %s", res.Code, res.Body)
	}
	if res.Body.Len() != 0 {
		t.Fatalf("empty file body len = %d, want 0", res.Body.Len())
	}
	if got := res.Header().Get(echo.HeaderContentLength); got != "0" {
		t.Fatalf("Content-Length = %q, want 0", got)
	}
	if got := res.Header().Get(echo.HeaderContentType); got != "text/plain" {
		t.Fatalf("Content-Type = %q, want text/plain", got)
	}
	if got := res.Header().Get(echo.HeaderCacheControl); got != "private, max-age=86400" {
		t.Fatalf("Cache-Control = %q, want private, max-age=86400", got)
	}
	if got := res.Header().Get("X-Content-Type-Options"); got != "nosniff" {
		t.Fatalf("X-Content-Type-Options = %q, want nosniff", got)
	}
	if got := res.Header().Get("Content-Security-Policy"); got != "default-src 'none'; sandbox" {
		t.Fatalf("Content-Security-Policy = %q", got)
	}
	disp := res.Header().Get(echo.HeaderContentDisposition)
	mediaType, params, err := mime.ParseMediaType(disp)
	if err != nil || mediaType != "attachment" || params["filename"] != "empty.txt" {
		t.Fatalf("Content-Disposition = %q (err=%v, params=%v)", disp, err, params)
	}

	apiRequest(t, e, http.MethodDelete, "/api/files/"+uploaded.ID, alice, "", http.StatusNoContent)
	apiRequest(t, e, http.MethodGet, "/api/files/"+uploaded.ID, alice, "", http.StatusNotFound)
}

func TestFilesValidationAndErrors(t *testing.T) {
	db, _ := startTestDatabase(t)
	storage := newLocalTestStorage(t)
	e := testRouterWithFiles(t, db, storage)

	t.Run("401 without X-Forwarded-User", func(t *testing.T) {
		req := multipartUploadRequest(t, "", "file", "a.txt", "text/plain", []byte("hi"))
		res := httptest.NewRecorder()
		e.ServeHTTP(res, req)
		if res.Code != http.StatusUnauthorized {
			t.Fatalf("POST /api/files without auth = %d, want 401", res.Code)
		}
		apiRequest(t, e, http.MethodGet, "/api/files/56bc4c03-1650-4c1a-8db3-879cf11c14be", "", "", http.StatusUnauthorized)
		apiRequest(t, e, http.MethodGet, "/api/files/56bc4c03-1650-4c1a-8db3-879cf11c14be/meta", "", "", http.StatusUnauthorized)
		apiRequest(t, e, http.MethodDelete, "/api/files/56bc4c03-1650-4c1a-8db3-879cf11c14be", "", "", http.StatusUnauthorized)
	})

	t.Run("400 on invalid multipart, unknown field, duplicate file, bad filename, bad UUID", func(t *testing.T) {
		// Content-Type が multipart でない
		apiRequest(t, e, http.MethodPost, "/api/files", alice, `{"file":"x"}`, http.StatusBadRequest)

		// file フィールドなし
		reqMissing := multipartUploadRequest(t, alice, "", "", "", nil)
		res := httptest.NewRecorder()
		e.ServeHTTP(res, reqMissing)
		if res.Code != http.StatusBadRequest {
			t.Fatalf("missing file field = %d, want 400", res.Code)
		}

		// 未知フィールド
		reqUnknown := multipartUploadRequest(t, alice, "other", "a.txt", "text/plain", []byte("hi"))
		res = httptest.NewRecorder()
		e.ServeHTTP(res, reqUnknown)
		if res.Code != http.StatusBadRequest {
			t.Fatalf("unknown field = %d, want 400", res.Code)
		}

		// 複数 file フィールド
		var dupBuf bytes.Buffer
		mw := multipart.NewWriter(&dupBuf)
		p1, _ := mw.CreateFormFile("file", "a.txt")
		_, _ = p1.Write([]byte("a"))
		p2, _ := mw.CreateFormFile("file", "b.txt")
		_, _ = p2.Write([]byte("b"))
		_ = mw.Close()
		reqDup := httptest.NewRequest(http.MethodPost, "/api/files", &dupBuf)
		reqDup.Header.Set(echo.HeaderContentType, mw.FormDataContentType())
		reqDup.Header.Set(handler.HeaderForwardedUser, alice)
		res = httptest.NewRecorder()
		e.ServeHTTP(res, reqDup)
		if res.Code != http.StatusBadRequest {
			t.Fatalf("duplicate file = %d, want 400", res.Code)
		}

		// ファイル名 256 文字超過
		longName := strings.Repeat("a", 256)
		reqLong := multipartUploadRequest(t, alice, "file", longName, "text/plain", []byte("hi"))
		res = httptest.NewRecorder()
		e.ServeHTTP(res, reqLong)
		if res.Code != http.StatusBadRequest {
			t.Fatalf("too long filename = %d, want 400", res.Code)
		}

		// 不正なファイル名（., .., 制御文字のみ, filename なし）
		for _, badName := range []string{".", "..", "\x00\x1f"} {
			reqBadName := multipartUploadRequest(t, alice, "file", badName, "text/plain", []byte("hi"))
			res = httptest.NewRecorder()
			e.ServeHTTP(res, reqBadName)
			if res.Code != http.StatusBadRequest {
				t.Fatalf("bad filename %q = %d, want 400", badName, res.Code)
			}
		}
		var noFileNameBuf bytes.Buffer
		mwNoName := multipart.NewWriter(&noFileNameBuf)
		_ = mwNoName.WriteField("file", "plain value without filename")
		_ = mwNoName.Close()
		reqNoName := httptest.NewRequest(http.MethodPost, "/api/files", &noFileNameBuf)
		reqNoName.Header.Set(echo.HeaderContentType, mwNoName.FormDataContentType())
		reqNoName.Header.Set(handler.HeaderForwardedUser, alice)
		res = httptest.NewRecorder()
		e.ServeHTTP(res, reqNoName)
		if res.Code != http.StatusBadRequest {
			t.Fatalf("missing filename = %d, want 400", res.Code)
		}

		// 不正な fileId
		apiRequest(t, e, http.MethodGet, "/api/files/not-a-uuid", alice, "", http.StatusBadRequest)
		apiRequest(t, e, http.MethodGet, "/api/files/not-a-uuid/meta", alice, "", http.StatusBadRequest)
		apiRequest(t, e, http.MethodDelete, "/api/files/not-a-uuid", alice, "", http.StatusBadRequest)
	})

	t.Run("404 on unknown fileId", func(t *testing.T) {
		missingID := "56bc4c03-1650-4c1a-8db3-879cf11c14be"
		apiRequest(t, e, http.MethodGet, "/api/files/"+missingID, alice, "", http.StatusNotFound)
		apiRequest(t, e, http.MethodGet, "/api/files/"+missingID+"/meta", alice, "", http.StatusNotFound)
		apiRequest(t, e, http.MethodDelete, "/api/files/"+missingID, alice, "", http.StatusNotFound)
	})

	t.Run("413 when file exceeds 30 MiB", func(t *testing.T) {
		oversized := make([]byte, handler.MaxFileUploadBytes+1)
		req := multipartUploadRequest(t, alice, "file", "big.bin", "application/octet-stream", oversized)
		res := httptest.NewRecorder()
		e.ServeHTTP(res, req)
		if res.Code != http.StatusRequestEntityTooLarge {
			t.Fatalf("oversized upload = %d, want 413: %s", res.Code, res.Body)
		}
	})

	t.Run("sanitizes path separators in filename and falls back on invalid MIME", func(t *testing.T) {
		pngMagic := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n', 0, 0, 0, 13}
		meta := uploadFileHelper(t, e, alice, `C:\Users\alice\shot.png`, "invalid", pngMagic)
		if meta.Name != "shot.png" {
			t.Fatalf("sanitized name = %q, want shot.png", meta.Name)
		}
		if meta.MIME != "image/png" {
			t.Fatalf("detected mime = %q, want image/png", meta.MIME)
		}
	})
}

func TestFilesDisabledStorageReturns503(t *testing.T) {
	db, _ := startTestDatabase(t)
	e := testRouterWithFiles(t, db, nil)

	req := multipartUploadRequest(t, alice, "file", "a.txt", "text/plain", []byte("hi"))
	res := httptest.NewRecorder()
	e.ServeHTTP(res, req)
	if res.Code != http.StatusServiceUnavailable {
		t.Fatalf("POST /api/files when disabled = %d, want 503", res.Code)
	}
	id := "56bc4c03-1650-4c1a-8db3-879cf11c14be"
	apiRequest(t, e, http.MethodGet, "/api/files/"+id, alice, "", http.StatusServiceUnavailable)
	apiRequest(t, e, http.MethodGet, "/api/files/"+id+"/meta", alice, "", http.StatusServiceUnavailable)
	apiRequest(t, e, http.MethodDelete, "/api/files/"+id, alice, "", http.StatusServiceUnavailable)
}

func TestR2FileStorageAdapter(t *testing.T) {
	type putMeta struct {
		contentLength    int64
		transferEncoding []string
	}
	var (
		mu       sync.Mutex
		objects  = make(map[string][]byte)
		putMetas = make(map[string]putMeta)
	)
	mockR2 := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		switch r.Method {
		case http.MethodPut:
			body, err := io.ReadAll(r.Body)
			if err != nil {
				w.WriteHeader(http.StatusInternalServerError)
				return
			}
			objects[r.URL.Path] = body
			putMetas[r.URL.Path] = putMeta{
				contentLength:    r.ContentLength,
				transferEncoding: append([]string(nil), r.TransferEncoding...),
			}
			w.WriteHeader(http.StatusOK)
		case http.MethodGet:
			data, ok := objects[r.URL.Path]
			if !ok {
				w.WriteHeader(http.StatusNotFound)
				_, _ = w.Write([]byte(`<Error><Code>NoSuchKey</Code></Error>`))
				return
			}
			w.WriteHeader(http.StatusOK)
			_, _ = w.Write(data)
		case http.MethodDelete:
			delete(objects, r.URL.Path)
			w.WriteHeader(http.StatusNoContent)
		default:
			w.WriteHeader(http.StatusMethodNotAllowed)
		}
	}))
	defer mockR2.Close()

	storage, err := handler.NewR2FileStorage(handler.R2FileStorageConfig{
		Endpoint:        mockR2.URL,
		Bucket:          "chiebukuro-files",
		AccessKeyID:     "test-access-key",
		SecretAccessKey: "test-secret-key",
		HTTPClient:      mockR2.Client(),
	})
	if err != nil {
		t.Fatalf("NewR2FileStorage: %v", err)
	}

	ctx := context.Background()
	key := "56bc4c03-1650-4c1a-8db3-879cf11c14be"
	content := []byte("hello r2")

	if err := storage.Put(ctx, key, bytes.NewReader(content), int64(len(content)), "text/plain"); err != nil {
		t.Fatalf("Put: %v", err)
	}

	rc, err := storage.Open(ctx, key)
	if err != nil {
		t.Fatalf("Open: %v", err)
	}
	got, err := io.ReadAll(rc)
	_ = rc.Close()
	if err != nil || !bytes.Equal(got, content) {
		t.Fatalf("Open content = %q (err=%v), want %q", got, err, content)
	}

	if err := storage.Delete(ctx, key); err != nil {
		t.Fatalf("Delete: %v", err)
	}

	if _, err := storage.Open(ctx, key); !errors.Is(err, handler.ErrFileObjectNotFound) {
		t.Fatalf("Open after Delete err = %v, want ErrFileObjectNotFound", err)
	}

	// UploadFile と同じ 0 バイトの *os.File でも Put / Open / Delete が動作することを確認する。
	emptyFile, err := os.CreateTemp(t.TempDir(), "empty-*")
	if err != nil {
		t.Fatalf("create temp empty file: %v", err)
	}
	defer emptyFile.Close()

	emptyKey := "c502c794-b5d3-4816-a5a1-1584a32c2102"
	if err := storage.Put(ctx, emptyKey, emptyFile, 0, "application/octet-stream"); err != nil {
		t.Fatalf("Put empty: %v", err)
	}
	mu.Lock()
	emptyPutMeta, ok := putMetas["/chiebukuro-files/"+emptyKey]
	mu.Unlock()
	if !ok || emptyPutMeta.contentLength != 0 || len(emptyPutMeta.transferEncoding) != 0 {
		t.Fatalf("Put empty request meta = %+v (ok=%v), want ContentLength=0 and no TransferEncoding", emptyPutMeta, ok)
	}
	emptyRC, err := storage.Open(ctx, emptyKey)
	if err != nil {
		t.Fatalf("Open empty: %v", err)
	}
	emptyGot, err := io.ReadAll(emptyRC)
	_ = emptyRC.Close()
	if err != nil || len(emptyGot) != 0 {
		t.Fatalf("Open empty content = %q (err=%v), want empty", emptyGot, err)
	}
	if err := storage.Delete(ctx, emptyKey); err != nil {
		t.Fatalf("Delete empty: %v", err)
	}
	if _, err := storage.Open(ctx, emptyKey); !errors.Is(err, handler.ErrFileObjectNotFound) {
		t.Fatalf("Open empty after Delete err = %v, want ErrFileObjectNotFound", err)
	}
}

type stubFileStorage struct {
	putErr    error
	openErr   error
	deleteErr error
	inner     handler.FileStorage
}

func (s *stubFileStorage) Put(ctx context.Context, key string, body io.Reader, size int64, contentType string) error {
	if s.putErr != nil {
		return s.putErr
	}
	return s.inner.Put(ctx, key, body, size, contentType)
}

func (s *stubFileStorage) Open(ctx context.Context, key string) (io.ReadCloser, error) {
	if s.openErr != nil {
		return nil, s.openErr
	}
	return s.inner.Open(ctx, key)
}

func (s *stubFileStorage) Delete(ctx context.Context, key string) error {
	if s.deleteErr != nil {
		return s.deleteErr
	}
	return s.inner.Delete(ctx, key)
}

func TestFilesStorageFailureHandling(t *testing.T) {
	db, _ := startTestDatabase(t)
	local := newLocalTestStorage(t)
	stub := &stubFileStorage{inner: local}
	e := testRouterWithFiles(t, db, stub)

	t.Run("Put error returns 503 and inserts no DB row", func(t *testing.T) {
		stub.putErr = errors.New("r2 put failed")
		defer func() { stub.putErr = nil }()

		req := multipartUploadRequest(t, alice, "file", "fail.txt", "text/plain", []byte("hello"))
		res := httptest.NewRecorder()
		e.ServeHTTP(res, req)
		if res.Code != http.StatusServiceUnavailable {
			t.Fatalf("POST /api/files on Put error = %d, want 503", res.Code)
		}
		var count int
		if err := db.Get(&count, `SELECT COUNT(*) FROM qa_files`); err != nil {
			t.Fatal(err)
		}
		if count != 0 {
			t.Fatalf("qa_files count = %d, want 0", count)
		}
	})

	uploaded := uploadFileHelper(t, e, alice, "ok.txt", "text/plain", []byte("hello"))

	t.Run("Open ErrFileObjectNotFound returns 404 and generic error returns 503", func(t *testing.T) {
		stub.openErr = handler.ErrFileObjectNotFound
		apiRequest(t, e, http.MethodGet, "/api/files/"+uploaded.ID, alice, "", http.StatusNotFound)

		stub.openErr = errors.New("r2 network error")
		apiRequest(t, e, http.MethodGet, "/api/files/"+uploaded.ID, alice, "", http.StatusServiceUnavailable)
		stub.openErr = nil
	})

	t.Run("Delete error returns 503 and rolls back DB row", func(t *testing.T) {
		stub.deleteErr = errors.New("r2 delete failed")
		apiRequest(t, e, http.MethodDelete, "/api/files/"+uploaded.ID, alice, "", http.StatusServiceUnavailable)
		stub.deleteErr = nil

		// ロールバックされているためメタデータが引き続き取得できる。
		apiRequest(t, e, http.MethodGet, "/api/files/"+uploaded.ID+"/meta", alice, "", http.StatusOK)
	})
}
