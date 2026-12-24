package handler

import (
	"bytes"
	"cmp"
	"container/list"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/labstack/echo/v4"
	"golang.org/x/sync/singleflight"
)

const (
	DefaultTraQAPIBaseURL    = "https://q.trap.jp/api/v3"
	DefaultStampCacheTTL     = 10 * time.Minute
	DefaultStampMissCooldown = 30 * time.Second
	// DefaultStampImageCacheTTL はスタンプ画像キャッシュの有効期限。
	// 一覧リフレッシュは List/Exists 呼び出し時の受動実行のため、画像のみ参照され続ける場合の
	// フォールバックとして TTL でも失効させる。
	DefaultStampImageCacheTTL          = 1 * time.Hour
	DefaultStampImageCacheMaxBytes     = 64 << 20  // 64 MiB
	DefaultStampImageDiskCacheMaxBytes = 512 << 20 // 512 MiB
	defaultStampHTTPTimeout            = 10 * time.Second
	maxStampResponseBytes              = 16 << 20 // 16 MiB
	maxStampImageBytes                 = 4 << 20  // 4 MiB
	stampImageCacheControl             = "private, max-age=86400"
)

var (
	ErrStampServiceUnavailable = errors.New("stamp service is unavailable")
	ErrStampNotFound           = errors.New("stamp not found")
)

type Stamp struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	FileID string `json:"-"`
}

type StampImage struct {
	ContentType string
	ETag        string
	Body        []byte
}

func computeStampImageETag(contentType string, body []byte) string {
	h := sha256.New()
	h.Write([]byte(contentType))
	h.Write([]byte{0})
	h.Write(body)
	return `"` + hex.EncodeToString(h.Sum(nil)) + `"`
}

type StampList struct {
	Items []Stamp `json:"items"`
}

// StampFetcher は traQ などからスタンプ一覧とスタンプ画像を取得する抽象。
type StampFetcher interface {
	FetchStamps(ctx context.Context) ([]Stamp, error)
	FetchStampImage(ctx context.Context, stampID string) (StampImage, error)
}

type StampStoreConfig struct {
	TTL                    time.Duration
	MissCooldown           time.Duration
	ImageCacheTTL          time.Duration
	ImageCacheMaxBytes     int
	ImageDiskCacheDir      string
	ImageDiskCacheMaxBytes int64
	Now                    func() time.Time
}

type cachedStampImage struct {
	stampID   string
	image     StampImage
	fetchedAt time.Time
}

type stampImageCache struct {
	mu         sync.Mutex
	maxBytes   int
	curBytes   int
	ttl        time.Duration
	now        func() time.Time
	generation uint64
	entries    map[string]*list.Element
	order      *list.List // front が最新、back が最古
}

func newStampImageCache(maxBytes int, ttl time.Duration, now func() time.Time) *stampImageCache {
	return &stampImageCache{
		maxBytes: maxBytes,
		ttl:      ttl,
		now:      now,
		entries:  make(map[string]*list.Element),
		order:    list.New(),
	}
}

// getRaw はキャッシュ内の画像（Body は不変として扱う）と現在の無効化世代を返す。
func (c *stampImageCache) getRaw(stampID string) (StampImage, uint64, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	gen := c.generation
	elem, ok := c.entries[stampID]
	if !ok {
		return StampImage{}, gen, false
	}
	entry := elem.Value.(*cachedStampImage)
	if c.now().Sub(entry.fetchedAt) >= c.ttl {
		c.removeLocked(elem)
		return StampImage{}, gen, false
	}
	c.order.MoveToFront(elem)
	return entry.image, gen, true
}

func (c *stampImageCache) get(stampID string) (StampImage, bool) {
	img, _, ok := c.getRaw(stampID)
	if !ok {
		return StampImage{}, false
	}
	return StampImage{
		ContentType: img.ContentType,
		ETag:        img.ETag,
		Body:        slices.Clone(img.Body),
	}, true
}

func (c *stampImageCache) getETag(stampID string) (string, bool) {
	c.mu.Lock()
	defer c.mu.Unlock()

	elem, ok := c.entries[stampID]
	if !ok {
		return "", false
	}
	entry := elem.Value.(*cachedStampImage)
	if c.now().Sub(entry.fetchedAt) >= c.ttl {
		c.removeLocked(elem)
		return "", false
	}
	c.order.MoveToFront(elem)
	return entry.image.ETag, entry.image.ETag != ""
}

func (c *stampImageCache) setIfGeneration(stampID string, img StampImage, fetchedAt time.Time, expectedGen uint64) {
	oversized := c.maxBytes <= 0 || len(img.Body) > c.maxBytes
	var copied StampImage
	if !oversized {
		copied = StampImage{
			ContentType: img.ContentType,
			ETag:        img.ETag,
			Body:        slices.Clone(img.Body),
		}
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	if c.generation != expectedGen {
		return
	}
	if oversized {
		if elem, ok := c.entries[stampID]; ok {
			c.removeLocked(elem)
		}
		return
	}

	now := c.now()
	if fetchedAt.IsZero() {
		fetchedAt = now
	}
	if now.Sub(fetchedAt) >= c.ttl {
		return
	}
	if elem, ok := c.entries[stampID]; ok {
		entry := elem.Value.(*cachedStampImage)
		c.curBytes -= len(entry.image.Body)
		entry.image = copied
		entry.fetchedAt = fetchedAt
		c.curBytes += len(copied.Body)
		c.order.MoveToFront(elem)
	} else {
		elem := c.order.PushFront(&cachedStampImage{
			stampID:   stampID,
			image:     copied,
			fetchedAt: fetchedAt,
		})
		c.entries[stampID] = elem
		c.curBytes += len(copied.Body)
	}

	for c.curBytes > c.maxBytes {
		oldest := c.order.Back()
		if oldest == nil {
			break
		}
		c.removeLocked(oldest)
	}
}

func (c *stampImageCache) invalidate(stampIDs []string) {
	if len(stampIDs) == 0 {
		return
	}
	c.mu.Lock()
	defer c.mu.Unlock()

	c.generation++
	for _, stampID := range stampIDs {
		if elem, ok := c.entries[stampID]; ok {
			c.removeLocked(elem)
		}
	}
}

func (c *stampImageCache) removeLocked(elem *list.Element) {
	entry := elem.Value.(*cachedStampImage)
	c.order.Remove(elem)
	delete(c.entries, entry.stampID)
	c.curBytes -= len(entry.image.Body)
}

type diskCachedStampImage struct {
	stampID     string
	fileName    string
	contentType string
	etag        string
	size        int64
	fetchedAt   time.Time
}

// stampImageDiskCache はスタンプ画像本体をローカルディスクに保存する L2 LRU キャッシュ。
// インデックスのみをメモリに持ち、画像バイナリの配信・読み込みは OS のページキャッシュを活用する。
type stampImageDiskCache struct {
	dir        string
	mu         sync.Mutex
	maxBytes   int64
	curBytes   int64
	ttl        time.Duration
	now        func() time.Time
	generation uint64
	seq        uint64
	entries    map[string]*list.Element
	order      *list.List // front が最新、back が最古
}

func newStampImageDiskCache(dir string, maxBytes int64, ttl time.Duration, now func() time.Time) (*stampImageDiskCache, error) {
	cleaned := filepath.Clean(strings.TrimSpace(dir))
	if cleaned == "" || cleaned == "." {
		return nil, errors.New("disk cache directory is empty")
	}
	if err := os.MkdirAll(cleaned, 0o700); err != nil {
		return nil, err
	}
	// 前回起動時の残存ファイルはメタデータと整合しないため削除してクリーンな状態で始める。
	dirEntries, err := os.ReadDir(cleaned)
	if err != nil {
		return nil, err
	}
	for _, entry := range dirEntries {
		if entry.IsDir() {
			continue
		}
		name := entry.Name()
		if strings.HasSuffix(name, ".img") || strings.HasPrefix(name, "tmp-") {
			_ = os.Remove(filepath.Join(cleaned, name))
		}
	}
	// 書き込み可否を起動時に確認し、利用できない環境では L1 のみにフォールバックできるようにする。
	probe, err := os.CreateTemp(cleaned, "tmp-probe-*")
	if err != nil {
		return nil, err
	}
	probePath := probe.Name()
	_ = probe.Close()
	_ = os.Remove(probePath)

	return &stampImageDiskCache{
		dir:      cleaned,
		maxBytes: maxBytes,
		ttl:      ttl,
		now:      now,
		entries:  make(map[string]*list.Element),
		order:    list.New(),
	}, nil
}

func (c *stampImageDiskCache) getETag(stampID string) (string, bool) {
	c.mu.Lock()
	elem, ok := c.entries[stampID]
	if !ok {
		c.mu.Unlock()
		return "", false
	}
	entry := elem.Value.(*diskCachedStampImage)
	if c.now().Sub(entry.fetchedAt) >= c.ttl {
		filePath := filepath.Join(c.dir, entry.fileName)
		c.removeLocked(elem)
		c.mu.Unlock()
		_ = os.Remove(filePath)
		return "", false
	}
	c.order.MoveToFront(elem)
	etag := entry.etag
	c.mu.Unlock()
	return etag, etag != ""
}

func (c *stampImageDiskCache) get(stampID string) (StampImage, time.Time, uint64, bool) {
	c.mu.Lock()
	gen := c.generation
	elem, ok := c.entries[stampID]
	if !ok {
		c.mu.Unlock()
		return StampImage{}, time.Time{}, gen, false
	}
	entry := elem.Value.(*diskCachedStampImage)
	if c.now().Sub(entry.fetchedAt) >= c.ttl {
		filePath := filepath.Join(c.dir, entry.fileName)
		c.removeLocked(elem)
		c.mu.Unlock()
		_ = os.Remove(filePath)
		return StampImage{}, time.Time{}, gen, false
	}
	c.order.MoveToFront(elem)
	fileName := entry.fileName
	contentType := entry.contentType
	etag := entry.etag
	fetchedAt := entry.fetchedAt
	c.mu.Unlock()

	body, err := os.ReadFile(filepath.Join(c.dir, fileName))
	if err != nil {
		c.mu.Lock()
		if cur, exists := c.entries[stampID]; exists && cur.Value.(*diskCachedStampImage).fileName == fileName {
			c.removeLocked(cur)
		}
		gen = c.generation
		c.mu.Unlock()
		return StampImage{}, time.Time{}, gen, false
	}
	return StampImage{
		ContentType: contentType,
		ETag:        etag,
		Body:        body,
	}, fetchedAt, gen, true
}

func (c *stampImageDiskCache) setIfGeneration(stampID string, img StampImage, fetchedAt time.Time, expectedGen uint64) {
	size := int64(len(img.Body))
	oversized := c.maxBytes <= 0 || size > c.maxBytes

	c.mu.Lock()
	if c.generation != expectedGen {
		c.mu.Unlock()
		return
	}
	if oversized {
		var oldPath string
		if elem, ok := c.entries[stampID]; ok {
			oldPath = filepath.Join(c.dir, elem.Value.(*diskCachedStampImage).fileName)
			c.removeLocked(elem)
		}
		c.mu.Unlock()
		if oldPath != "" {
			_ = os.Remove(oldPath)
		}
		return
	}
	c.seq++
	// stampID をファイル名に含めないことでパストラバーサルを構造的に防ぐ。
	fileName := fmt.Sprintf("%d.img", c.seq)
	c.mu.Unlock()

	finalPath := filepath.Join(c.dir, fileName)
	tmpFile, err := os.CreateTemp(c.dir, "tmp-*")
	if err != nil {
		log.Printf("stamps: failed to create disk cache temp file: %v", err)
		return
	}
	tmpPath := tmpFile.Name()
	if _, err := tmpFile.Write(img.Body); err != nil {
		_ = tmpFile.Close()
		_ = os.Remove(tmpPath)
		log.Printf("stamps: failed to write disk cache temp file: %v", err)
		return
	}
	if err := tmpFile.Close(); err != nil {
		_ = os.Remove(tmpPath)
		log.Printf("stamps: failed to close disk cache temp file: %v", err)
		return
	}
	if err := os.Rename(tmpPath, finalPath); err != nil {
		_ = os.Remove(tmpPath)
		log.Printf("stamps: failed to commit disk cache file: %v", err)
		return
	}

	var toRemove []string
	c.mu.Lock()
	if c.generation != expectedGen {
		c.mu.Unlock()
		_ = os.Remove(finalPath)
		return
	}
	now := c.now()
	if fetchedAt.IsZero() {
		fetchedAt = now
	}
	if now.Sub(fetchedAt) >= c.ttl {
		c.mu.Unlock()
		_ = os.Remove(finalPath)
		return
	}
	if elem, ok := c.entries[stampID]; ok {
		entry := elem.Value.(*diskCachedStampImage)
		toRemove = append(toRemove, filepath.Join(c.dir, entry.fileName))
		c.curBytes -= entry.size
		entry.fileName = fileName
		entry.contentType = img.ContentType
		entry.etag = img.ETag
		entry.size = size
		entry.fetchedAt = fetchedAt
		c.curBytes += size
		c.order.MoveToFront(elem)
	} else {
		elem := c.order.PushFront(&diskCachedStampImage{
			stampID:     stampID,
			fileName:    fileName,
			contentType: img.ContentType,
			etag:        img.ETag,
			size:        size,
			fetchedAt:   fetchedAt,
		})
		c.entries[stampID] = elem
		c.curBytes += size
	}
	for c.curBytes > c.maxBytes {
		oldest := c.order.Back()
		if oldest == nil {
			break
		}
		toRemove = append(toRemove, filepath.Join(c.dir, oldest.Value.(*diskCachedStampImage).fileName))
		c.removeLocked(oldest)
	}
	c.mu.Unlock()

	for _, path := range toRemove {
		_ = os.Remove(path)
	}
}

func (c *stampImageDiskCache) invalidate(stampIDs []string) {
	if len(stampIDs) == 0 {
		return
	}
	var toRemove []string
	c.mu.Lock()
	c.generation++
	for _, stampID := range stampIDs {
		if elem, ok := c.entries[stampID]; ok {
			toRemove = append(toRemove, filepath.Join(c.dir, elem.Value.(*diskCachedStampImage).fileName))
			c.removeLocked(elem)
		}
	}
	c.mu.Unlock()

	for _, path := range toRemove {
		_ = os.Remove(path)
	}
}

func (c *stampImageDiskCache) removeLocked(elem *list.Element) {
	entry := elem.Value.(*diskCachedStampImage)
	c.order.Remove(elem)
	delete(c.entries, entry.stampID)
	c.curBytes -= entry.size
}

// StampStore はスタンプ一覧と画像をキャッシュし、検索・存在確認・画像取得を提供する。
type StampStore struct {
	fetcher      StampFetcher
	ttl          time.Duration
	missCooldown time.Duration
	now          func() time.Time

	refreshMu sync.Mutex

	mu            sync.RWMutex
	stamps        []Stamp
	byID          map[string]Stamp
	loaded        bool
	fetchedAt     time.Time
	lastAttemptAt time.Time

	imageCache *stampImageCache
	diskCache  *stampImageDiskCache
	imageGroup singleflight.Group
}

func NewStampStore(fetcher StampFetcher, cfg StampStoreConfig) *StampStore {
	ttl := cfg.TTL
	if ttl <= 0 {
		ttl = DefaultStampCacheTTL
	}
	missCooldown := cfg.MissCooldown
	if missCooldown <= 0 {
		missCooldown = DefaultStampMissCooldown
	}
	imageCacheTTL := cfg.ImageCacheTTL
	if imageCacheTTL <= 0 {
		imageCacheTTL = DefaultStampImageCacheTTL
	}
	imageCacheMaxBytes := cfg.ImageCacheMaxBytes
	if imageCacheMaxBytes <= 0 {
		imageCacheMaxBytes = DefaultStampImageCacheMaxBytes
	}
	diskCacheMaxBytes := cfg.ImageDiskCacheMaxBytes
	if diskCacheMaxBytes <= 0 {
		diskCacheMaxBytes = DefaultStampImageDiskCacheMaxBytes
	}
	now := cfg.Now
	if now == nil {
		now = time.Now
	}

	var diskCache *stampImageDiskCache
	if strings.TrimSpace(cfg.ImageDiskCacheDir) != "" {
		dc, err := newStampImageDiskCache(cfg.ImageDiskCacheDir, diskCacheMaxBytes, imageCacheTTL, now)
		if err != nil {
			log.Printf("stamps: disk cache disabled (%s): %v", cfg.ImageDiskCacheDir, err)
		} else {
			diskCache = dc
		}
	}

	return &StampStore{
		fetcher:      fetcher,
		ttl:          ttl,
		missCooldown: missCooldown,
		now:          now,
		byID:         make(map[string]Stamp),
		imageCache:   newStampImageCache(imageCacheMaxBytes, imageCacheTTL, now),
		diskCache:    diskCache,
	}
}

func (s *StampStore) hasUsableCacheLocked() bool {
	if !s.loaded {
		return false
	}
	now := s.now()
	if now.Sub(s.fetchedAt) < s.ttl {
		return true
	}
	// TTL 超過後に直近の更新試行が失敗した直後は、クールダウン中は stale キャッシュを返す。
	return !s.lastAttemptAt.IsZero() && now.Sub(s.lastAttemptAt) < s.missCooldown
}

func (s *StampStore) ensureFresh(ctx context.Context) error {
	s.mu.RLock()
	usable := s.hasUsableCacheLocked()
	inInitialCooldown := !s.loaded && !s.lastAttemptAt.IsZero() && s.now().Sub(s.lastAttemptAt) < s.missCooldown
	s.mu.RUnlock()
	if usable {
		return nil
	}
	if inInitialCooldown {
		return ErrStampServiceUnavailable
	}

	s.refreshMu.Lock()
	defer s.refreshMu.Unlock()

	s.mu.RLock()
	usable = s.hasUsableCacheLocked()
	inInitialCooldown = !s.loaded && !s.lastAttemptAt.IsZero() && s.now().Sub(s.lastAttemptAt) < s.missCooldown
	s.mu.RUnlock()
	if usable {
		return nil
	}
	if inInitialCooldown {
		return ErrStampServiceUnavailable
	}

	return s.refreshLocked(ctx)
}

func (s *StampStore) refreshOnMiss(ctx context.Context) {
	s.mu.RLock()
	inCooldown := !s.lastAttemptAt.IsZero() && s.now().Sub(s.lastAttemptAt) < s.missCooldown
	s.mu.RUnlock()
	if inCooldown {
		return
	}

	s.refreshMu.Lock()
	defer s.refreshMu.Unlock()

	s.mu.RLock()
	inCooldown = !s.lastAttemptAt.IsZero() && s.now().Sub(s.lastAttemptAt) < s.missCooldown
	s.mu.RUnlock()
	if inCooldown {
		return
	}

	_ = s.refreshLocked(ctx)
}

func (s *StampStore) refreshLocked(ctx context.Context) error {
	// 1 リクエストの切断で共有キャッシュ更新や後続リクエストが道連れにならないよう、
	// キャンセルを切り離しつつ明示的なタイムアウトを付ける。
	fetchCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), defaultStampHTTPTimeout)
	defer cancel()
	raw, err := s.fetcher.FetchStamps(fetchCtx)

	now := s.now()
	s.mu.Lock()
	s.lastAttemptAt = now
	if err != nil {
		hasCache := s.loaded
		s.mu.Unlock()
		log.Printf("stamps: failed to refresh from traQ: %v", err)
		if hasCache {
			return nil
		}
		return ErrStampServiceUnavailable
	}

	normalized := make([]Stamp, 0, len(raw))
	byID := make(map[string]Stamp, len(raw))
	for _, st := range raw {
		id := strings.ToLower(strings.TrimSpace(st.ID))
		if id == "" || st.Name == "" {
			continue
		}
		if _, dup := byID[id]; dup {
			continue
		}
		item := Stamp{
			ID:     id,
			Name:   st.Name,
			FileID: strings.TrimSpace(st.FileID),
		}
		byID[id] = item
		normalized = append(normalized, item)
	}
	slices.SortFunc(normalized, func(a, b Stamp) int {
		if c := cmp.Compare(a.Name, b.Name); c != 0 {
			return c
		}
		return cmp.Compare(a.ID, b.ID)
	})

	var invalidated []string
	for id, oldStamp := range s.byID {
		newStamp, exists := byID[id]
		if !exists || oldStamp.FileID != newStamp.FileID {
			invalidated = append(invalidated, id)
		}
	}

	s.stamps = normalized
	s.byID = byID
	s.loaded = true
	s.fetchedAt = s.now()
	s.mu.Unlock()

	if len(invalidated) > 0 {
		s.imageCache.invalidate(invalidated)
		if s.diskCache != nil {
			s.diskCache.invalidate(invalidated)
		}
		for _, id := range invalidated {
			s.imageGroup.Forget(id)
		}
	}
	return nil
}

// List はキャッシュ済みの全スタンプ一覧（name 昇順）のコピーを返す。
func (s *StampStore) List(ctx context.Context) ([]Stamp, error) {
	if err := s.ensureFresh(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	stamps := slices.Clone(s.stamps)
	s.mu.RUnlock()
	return stamps, nil
}

// Exists は指定された stampID（小文字正規化済み）が存在するか確認する。
// キャッシュミス時はクールダウン経過後であれば 1 回だけ再取得して確認する。
func (s *StampStore) Exists(ctx context.Context, stampID string) (bool, error) {
	if err := s.ensureFresh(ctx); err != nil {
		return false, err
	}
	s.mu.RLock()
	_, ok := s.byID[stampID]
	s.mu.RUnlock()
	if ok {
		return true, nil
	}

	s.refreshOnMiss(ctx)

	s.mu.RLock()
	_, ok = s.byID[stampID]
	s.mu.RUnlock()
	return ok, nil
}

// DiskCacheEnabled はローカルディスクキャッシュ（L2）が有効かどうかを返す。
func (s *StampStore) DiskCacheEnabled() bool {
	return s.diskCache != nil
}

// CachedImageETag は L1 または L2 にキャッシュされている有効なスタンプ画像の ETag を返す。
// 304 Not Modified の早期判定に使い、画像本体のディスク読み込みやスライス複製を避ける。
func (s *StampStore) CachedImageETag(stampID string) (string, bool) {
	if etag, ok := s.imageCache.getETag(stampID); ok {
		return etag, true
	}
	if s.diskCache != nil {
		if etag, ok := s.diskCache.getETag(stampID); ok {
			return etag, true
		}
	}
	return "", false
}

// FetchImage は指定された stampID（小文字正規化済み）の画像データを取得する。
// インメモリキャッシュ（L1）またはディスクキャッシュ（L2）にヒットした場合は即座に返し、
// キャッシュミス時は同一 stampID への同時取得を 1 リクエストにまとめて上流から取得する。
func (s *StampStore) FetchImage(ctx context.Context, stampID string) (StampImage, error) {
	if img, ok := s.imageCache.get(stampID); ok {
		return img, nil
	}
	if ctx.Err() != nil {
		return StampImage{}, ErrStampServiceUnavailable
	}

	ch := s.imageGroup.DoChan(stampID, func() (any, error) {
		img, l1Gen, ok := s.imageCache.getRaw(stampID)
		if ok {
			return img, nil
		}
		var diskGen uint64
		if s.diskCache != nil {
			var (
				fetchedAt time.Time
				hit       bool
			)
			img, fetchedAt, diskGen, hit = s.diskCache.get(stampID)
			if hit {
				s.imageCache.setIfGeneration(stampID, img, fetchedAt, l1Gen)
				return img, nil
			}
		}
		// 1 リクエストの切断で共有取得や後続リクエストが道連れにならないよう、
		// キャンセルを切り離しつつ明示的なタイムアウトを付ける。
		fetchCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), defaultStampHTTPTimeout)
		defer cancel()

		img, err := s.fetcher.FetchStampImage(fetchCtx, stampID)
		if err != nil {
			if errors.Is(err, ErrStampNotFound) {
				return StampImage{}, ErrStampNotFound
			}
			log.Printf("stamps: failed to fetch image %s from traQ: %v", stampID, err)
			return StampImage{}, ErrStampServiceUnavailable
		}
		if img.ETag == "" {
			img.ETag = computeStampImageETag(img.ContentType, img.Body)
		}
		fetchedAt := s.now()
		s.imageCache.setIfGeneration(stampID, img, fetchedAt, l1Gen)
		if s.diskCache != nil {
			s.diskCache.setIfGeneration(stampID, img, fetchedAt, diskGen)
		}
		return img, nil
	})

	select {
	case <-ctx.Done():
		return StampImage{}, ErrStampServiceUnavailable
	case res := <-ch:
		if res.Err != nil {
			return StampImage{}, res.Err
		}
		img := res.Val.(StampImage)
		return StampImage{
			ContentType: img.ContentType,
			ETag:        img.ETag,
			Body:        slices.Clone(img.Body),
		}, nil
	}
}

// HTTPTraQStampFetcher は traQ API v3 の GET /stamps および GET /stamps/:stampId/image から情報を取得する。
type HTTPTraQStampFetcher struct {
	baseURL string
	token   string
	client  *http.Client
}

func NewHTTPTraQStampFetcher(baseURL, token string, client *http.Client) *HTTPTraQStampFetcher {
	if client == nil {
		transport := http.DefaultTransport.(*http.Transport).Clone()
		transport.MaxIdleConns = 100
		transport.MaxIdleConnsPerHost = 64
		client = &http.Client{
			Timeout:   defaultStampHTTPTimeout,
			Transport: transport,
		}
	}
	return &HTTPTraQStampFetcher{
		baseURL: strings.TrimRight(strings.TrimSpace(baseURL), "/"),
		token:   strings.TrimSpace(token),
		client:  client,
	}
}

func (f *HTTPTraQStampFetcher) FetchStamps(ctx context.Context) ([]Stamp, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, f.baseURL+"/stamps", nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+f.token)
	req.Header.Set("Accept", "application/json")

	resp, err := f.client.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return nil, fmt.Errorf("traQ GET /stamps returned status %d: %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	var payload []struct {
		ID     string `json:"id"`
		Name   string `json:"name"`
		FileID string `json:"fileId"`
	}
	if err := json.NewDecoder(io.LimitReader(resp.Body, maxStampResponseBytes)).Decode(&payload); err != nil {
		return nil, fmt.Errorf("decode traQ /stamps response: %w", err)
	}

	stamps := make([]Stamp, 0, len(payload))
	for _, item := range payload {
		stamps = append(stamps, Stamp{
			ID:     item.ID,
			Name:   item.Name,
			FileID: item.FileID,
		})
	}
	return stamps, nil
}

func (f *HTTPTraQStampFetcher) FetchStampImage(ctx context.Context, stampID string) (StampImage, error) {
	endpoint := f.baseURL + "/stamps/" + url.PathEscape(stampID) + "/image"
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return StampImage{}, err
	}
	req.Header.Set("Authorization", "Bearer "+f.token)

	resp, err := f.client.Do(req)
	if err != nil {
		return StampImage{}, err
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return StampImage{}, ErrStampNotFound
	}
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(io.LimitReader(resp.Body, 512))
		return StampImage{}, fmt.Errorf("traQ GET /stamps/%s/image returned status %d: %s", stampID, resp.StatusCode, strings.TrimSpace(string(body)))
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, maxStampImageBytes+1))
	if err != nil {
		return StampImage{}, err
	}
	if len(body) == 0 {
		return StampImage{}, fmt.Errorf("traQ stamp image %s returned empty body", stampID)
	}
	if len(body) > maxStampImageBytes {
		return StampImage{}, fmt.Errorf("traQ stamp image %s exceeds %d bytes", stampID, maxStampImageBytes)
	}
	rawContentType := strings.TrimSpace(resp.Header.Get("Content-Type"))
	if rawContentType == "" {
		rawContentType = http.DetectContentType(body)
	}
	mediaType, _, err := mime.ParseMediaType(rawContentType)
	// traQ の Unicode スタンプは image/svg+xml で返るため image/* を許可し、
	// GetStampImage 側の CSP (default-src 'none'; sandbox) と nosniff でスクリプト実行を防ぐ。
	if err != nil || !strings.HasPrefix(mediaType, "image/") {
		return StampImage{}, fmt.Errorf("traQ stamp image %s returned disallowed Content-Type %q", stampID, rawContentType)
	}
	return StampImage{
		ContentType: mediaType,
		Body:        body,
	}, nil
}

// 1x1 透明 PNG（ローカル開発の fake プロバイダ用）
var fakeStampPNG = []byte{
	0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a,
	0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52,
	0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
	0x08, 0x06, 0x00, 0x00, 0x00, 0x1f, 0x15, 0xc4,
	0x89, 0x00, 0x00, 0x00, 0x0a, 0x49, 0x44, 0x41,
	0x54, 0x78, 0x9c, 0x63, 0x00, 0x01, 0x00, 0x00,
	0x05, 0x00, 0x01, 0x0d, 0x0a, 0x2d, 0xb4, 0x00,
	0x00, 0x00, 0x00, 0x49, 0x45, 0x4e, 0x44, 0xae,
	0x42, 0x60, 0x82,
}

// FakeStampFetcher はローカル開発・テスト用に固定のスタンプ一覧とダミー画像を返す。
type FakeStampFetcher struct {
	stamps []Stamp
}

func NewFakeStampFetcher(stamps []Stamp) *FakeStampFetcher {
	if len(stamps) == 0 {
		stamps = []Stamp{
			{ID: "56bc4c03-1650-4c1a-8db3-879cf11c14be", Name: "thumbsup"},
			{ID: "c502c794-b5d3-4816-a5a1-1584a32c2102", Name: "tada"},
			{ID: "a1b2c3d4-e5f6-4a7b-8c9d-0e1f2a3b4c5d", Name: "kusa"},
			{ID: "b2c3d4e5-f6a7-4b8c-9d0e-1f2a3b4c5d6e", Name: "go"},
			{ID: "c3d4e5f6-a7b8-4c9d-0e1f-2a3b4c5d6e7f", Name: "gopher"},
		}
	}
	copied := slices.Clone(stamps)
	return &FakeStampFetcher{stamps: copied}
}

func (f *FakeStampFetcher) FetchStamps(_ context.Context) ([]Stamp, error) {
	return slices.Clone(f.stamps), nil
}

func (f *FakeStampFetcher) FetchStampImage(_ context.Context, stampID string) (StampImage, error) {
	for _, st := range f.stamps {
		if strings.EqualFold(st.ID, stampID) {
			return StampImage{
				ContentType: "image/png",
				Body:        slices.Clone(fakeStampPNG),
			}, nil
		}
	}
	return StampImage{}, ErrStampNotFound
}

func queryStampMatch(params url.Values, hasQuery bool) (string, error) {
	values, ok := params["match"]
	if !ok {
		return "partial", nil
	}
	if !hasQuery {
		return "", badRequest("match requires query")
	}
	if len(values) != 1 {
		return "", badRequest("match must be specified once")
	}
	switch values[0] {
	case "prefix", "partial":
		return values[0], nil
	default:
		return "", badRequest("match must be prefix or partial")
	}
}

// ListStamps は GET /api/stamps。スタンプ一覧または入力補完候補を返す。
func (h *Handler) ListStamps(c echo.Context) error {
	params, err := parseQueryParams(c)
	if err != nil {
		return err
	}
	queryText, hasQuery, err := querySuggestionText(params, false)
	if err != nil {
		return err
	}
	matchMode, err := queryStampMatch(params, hasQuery)
	if err != nil {
		return err
	}
	limit, hasLimit, err := querySuggestionLimit(params, defaultSuggestionLimit, hasQuery)
	if err != nil {
		return err
	}

	if h.stampStore == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "Stamp service is unavailable")
	}
	all, err := h.stampStore.List(c.Request().Context())
	if err != nil {
		if errors.Is(err, ErrStampServiceUnavailable) {
			return echo.NewHTTPError(http.StatusServiceUnavailable, "Stamp service is unavailable")
		}
		return err
	}

	var matched []Stamp
	if !hasQuery {
		matched = all
	} else {
		needle := strings.ToLower(queryText)
		if matchMode == "prefix" {
			matched = make([]Stamp, 0)
			for _, st := range all {
				if strings.HasPrefix(strings.ToLower(st.Name), needle) {
					matched = append(matched, st)
				}
			}
		} else {
			var exact, prefix, partial []Stamp
			for _, st := range all {
				lowerName := strings.ToLower(st.Name)
				switch {
				case lowerName == needle:
					exact = append(exact, st)
				case strings.HasPrefix(lowerName, needle):
					prefix = append(prefix, st)
				case strings.Contains(lowerName, needle):
					partial = append(partial, st)
				}
			}
			matched = make([]Stamp, 0, len(exact)+len(prefix)+len(partial))
			matched = append(matched, exact...)
			matched = append(matched, prefix...)
			matched = append(matched, partial...)
		}
	}

	if hasLimit && int(limit) < len(matched) {
		matched = matched[:limit]
	}
	items := make([]Stamp, len(matched))
	copy(items, matched)
	return c.JSON(http.StatusOK, StampList{Items: items})
}

// etagMatches は RFC 9110 の If-None-Match 弱比較で一致判定する。
func etagMatches(ifNoneMatch, etag string) bool {
	if etag == "" {
		return false
	}
	target := strings.TrimPrefix(etag, "W/")
	for part := range strings.SplitSeq(ifNoneMatch, ",") {
		candidate := strings.TrimSpace(part)
		if candidate == "*" {
			return true
		}
		if strings.TrimPrefix(candidate, "W/") == target {
			return true
		}
	}
	return false
}

// GetStampImage は GET /api/stamps/:stampId/image。traQ のスタンプ画像を中継配信する。
func (h *Handler) GetStampImage(c echo.Context) error {
	stampID, err := parseStampID(c)
	if err != nil {
		return err
	}
	if h.stampStore == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "Stamp service is unavailable")
	}
	if inm := c.Request().Header.Get("If-None-Match"); inm != "" {
		if etag, ok := h.stampStore.CachedImageETag(stampID); ok && etagMatches(inm, etag) {
			c.Response().Header().Set(echo.HeaderCacheControl, stampImageCacheControl)
			c.Response().Header().Set("X-Content-Type-Options", "nosniff")
			c.Response().Header().Set("Content-Security-Policy", "default-src 'none'; sandbox")
			c.Response().Header().Set("ETag", etag)
			return c.NoContent(http.StatusNotModified)
		}
	}
	img, err := h.stampStore.FetchImage(c.Request().Context(), stampID)
	if err != nil {
		if errors.Is(err, ErrStampNotFound) {
			return echo.NewHTTPError(http.StatusNotFound, "Stamp not found")
		}
		if errors.Is(err, ErrStampServiceUnavailable) {
			return echo.NewHTTPError(http.StatusServiceUnavailable, "Stamp service is unavailable")
		}
		return err
	}
	c.Response().Header().Set(echo.HeaderCacheControl, stampImageCacheControl)
	c.Response().Header().Set("X-Content-Type-Options", "nosniff")
	c.Response().Header().Set("Content-Security-Policy", "default-src 'none'; sandbox")
	if img.ETag != "" {
		c.Response().Header().Set("ETag", img.ETag)
	}
	c.Response().Header().Set(echo.HeaderContentType, img.ContentType)
	http.ServeContent(c.Response(), c.Request(), "", time.Time{}, bytes.NewReader(img.Body))
	return nil
}
