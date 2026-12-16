package handler

import (
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/labstack/echo/v4"
)

const (
	DefaultTraQAPIBaseURL    = "https://q.trap.jp/api/v3"
	DefaultStampCacheTTL     = 10 * time.Minute
	DefaultStampMissCooldown = 30 * time.Second
	defaultStampHTTPTimeout  = 10 * time.Second
	maxStampResponseBytes    = 16 << 20 // 16 MiB
)

var ErrStampServiceUnavailable = errors.New("stamp service is unavailable")

type Stamp struct {
	ID     string `json:"id"`
	Name   string `json:"name"`
	FileID string `json:"fileId"`
}

type StampList struct {
	Items []Stamp `json:"items"`
}

// StampFetcher は traQ などからスタンプ一覧を取得する抽象。
type StampFetcher interface {
	FetchStamps(ctx context.Context) ([]Stamp, error)
}

type StampStoreConfig struct {
	TTL          time.Duration
	MissCooldown time.Duration
	Now          func() time.Time
}

// StampStore はスタンプ一覧をインメモリキャッシュし、検索と存在確認を提供する。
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
	}
}

func (s *StampStore) ensureFresh(ctx context.Context) error {
	s.mu.RLock()
	loaded := s.loaded
	fresh := loaded && s.now().Sub(s.fetchedAt) < s.ttl
	s.mu.RUnlock()
	if fresh {
		return nil
	}

	s.refreshMu.Lock()
	defer s.refreshMu.Unlock()

	s.mu.RLock()
	loaded = s.loaded
	fresh = loaded && s.now().Sub(s.fetchedAt) < s.ttl
	s.mu.RUnlock()
	if fresh {
		return nil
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
	attemptAt := s.now()
	raw, err := s.fetcher.FetchStamps(ctx)

	s.mu.Lock()
	s.lastAttemptAt = attemptAt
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
		fileID := strings.ToLower(strings.TrimSpace(st.FileID))
		if id == "" || st.Name == "" {
			continue
		}
		if _, dup := byID[id]; dup {
			continue
		}
		item := Stamp{
			ID:     id,
			Name:   st.Name,
			FileID: fileID,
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

	s.stamps = normalized
	s.byID = byID
	s.loaded = true
	s.fetchedAt = s.now()
	s.mu.Unlock()
	return nil
}

// List はキャッシュ済みの全スタンプ一覧（name 昇順）を返す。
func (s *StampStore) List(ctx context.Context) ([]Stamp, error) {
	if err := s.ensureFresh(ctx); err != nil {
		return nil, err
	}
	s.mu.RLock()
	stamps := s.stamps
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

// HTTPTraQStampFetcher は traQ API v3 の GET /stamps からスタンプ一覧を取得する。
type HTTPTraQStampFetcher struct {
	endpoint string
	token    string
	client   *http.Client
}

func NewHTTPTraQStampFetcher(baseURL, token string, client *http.Client) *HTTPTraQStampFetcher {
	if client == nil {
		client = &http.Client{Timeout: defaultStampHTTPTimeout}
	}
	return &HTTPTraQStampFetcher{
		endpoint: strings.TrimRight(baseURL, "/") + "/stamps",
		token:    token,
		client:   client,
	}
}

func (f *HTTPTraQStampFetcher) FetchStamps(ctx context.Context) ([]Stamp, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, f.endpoint, nil)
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

// FakeStampFetcher はローカル開発・テスト用に固定のスタンプ一覧を返す。
type FakeStampFetcher struct {
	stamps []Stamp
}

func NewFakeStampFetcher(stamps []Stamp) *FakeStampFetcher {
	if len(stamps) == 0 {
		stamps = []Stamp{
			{ID: "56bc4c03-1650-4c1a-8db3-879cf11c14be", Name: "thumbsup", FileID: "11111111-1111-4111-8111-111111111101"},
			{ID: "c502c794-b5d3-4816-a5a1-1584a32c2102", Name: "tada", FileID: "11111111-1111-4111-8111-111111111102"},
			{ID: "a1b2c3d4-e5f6-4a7b-8c9d-0e1f2a3b4c5d", Name: "kusa", FileID: "11111111-1111-4111-8111-111111111103"},
			{ID: "b2c3d4e5-f6a7-4b8c-9d0e-1f2a3b4c5d6e", Name: "go", FileID: "11111111-1111-4111-8111-111111111104"},
			{ID: "c3d4e5f6-a7b8-4c9d-0e1f-2a3b4c5d6e7f", Name: "gopher", FileID: "11111111-1111-4111-8111-111111111105"},
		}
	}
	copied := slices.Clone(stamps)
	return &FakeStampFetcher{stamps: copied}
}

func (f *FakeStampFetcher) FetchStamps(_ context.Context) ([]Stamp, error) {
	return slices.Clone(f.stamps), nil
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
