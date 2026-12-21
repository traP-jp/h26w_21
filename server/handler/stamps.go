package handler

import (
	"cmp"
	"container/list"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"mime"
	"net/http"
	"net/url"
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
	DefaultStampImageCacheTTL      = 1 * time.Hour
	DefaultStampImageCacheMaxBytes = 64 << 20 // 64 MiB
	defaultStampHTTPTimeout        = 10 * time.Second
	maxStampResponseBytes          = 16 << 20 // 16 MiB
	maxStampImageBytes             = 4 << 20  // 4 MiB
	stampImageCacheControl         = "private, max-age=86400"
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
	Body        []byte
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
	TTL                time.Duration
	MissCooldown       time.Duration
	ImageCacheTTL      time.Duration
	ImageCacheMaxBytes int
	Now                func() time.Time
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
		Body:        slices.Clone(img.Body),
	}, true
}

func (c *stampImageCache) setIfGeneration(stampID string, img StampImage, expectedGen uint64) {
	oversized := c.maxBytes <= 0 || len(img.Body) > c.maxBytes
	var copied StampImage
	if !oversized {
		copied = StampImage{
			ContentType: img.ContentType,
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
	if elem, ok := c.entries[stampID]; ok {
		entry := elem.Value.(*cachedStampImage)
		c.curBytes -= len(entry.image.Body)
		entry.image = copied
		entry.fetchedAt = now
		c.curBytes += len(copied.Body)
		c.order.MoveToFront(elem)
	} else {
		elem := c.order.PushFront(&cachedStampImage{
			stampID:   stampID,
			image:     copied,
			fetchedAt: now,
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

// StampStore はスタンプ一覧と画像をインメモリキャッシュし、検索・存在確認・画像取得を提供する。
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
	now := cfg.Now
	if now == nil {
		now = time.Now
	}
	return &StampStore{
		fetcher:      fetcher,
		ttl:          ttl,
		missCooldown: missCooldown,
		now:          now,
		byID:         make(map[string]Stamp),
		imageCache:   newStampImageCache(imageCacheMaxBytes, imageCacheTTL, now),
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

// FetchImage は指定された stampID（小文字正規化済み）の画像データを取得する。
// インメモリキャッシュにヒットした場合は即座に返し、キャッシュミス時は同一 stampID への
// 同時取得を 1 リクエストにまとめて上流から取得する。
func (s *StampStore) FetchImage(ctx context.Context, stampID string) (StampImage, error) {
	if img, ok := s.imageCache.get(stampID); ok {
		return img, nil
	}
	if ctx.Err() != nil {
		return StampImage{}, ErrStampServiceUnavailable
	}

	ch := s.imageGroup.DoChan(stampID, func() (any, error) {
		img, gen, ok := s.imageCache.getRaw(stampID)
		if ok {
			return img, nil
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
		s.imageCache.setIfGeneration(stampID, img, gen)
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

// GetStampImage は GET /api/stamps/:stampId/image。traQ のスタンプ画像を中継配信する。
func (h *Handler) GetStampImage(c echo.Context) error {
	stampID, err := parseStampID(c)
	if err != nil {
		return err
	}
	if h.stampStore == nil {
		return echo.NewHTTPError(http.StatusServiceUnavailable, "Stamp service is unavailable")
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
	return c.Blob(http.StatusOK, img.ContentType, img.Body)
}
