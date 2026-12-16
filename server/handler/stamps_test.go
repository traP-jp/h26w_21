package handler_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jmoiron/sqlx"
	"github.com/labstack/echo/v4"

	"github.com/traP-jp/h26w_21/server/handler"
)

func testRouterWithStamps(db *sqlx.DB, store *handler.StampStore) *echo.Echo {
	e := echo.New()
	h := handler.New(db).WithStampStore(store)
	e.Use(h.RequireMember)
	h.RegisterRoutes(e)
	e.GET("/*", func(c echo.Context) error { return c.String(http.StatusOK, "index.html") })
	return e
}

type fakeClock struct {
	mu  sync.Mutex
	now time.Time
}

func newFakeClock(start time.Time) *fakeClock {
	return &fakeClock{now: start}
}

func (c *fakeClock) Now() time.Time {
	c.mu.Lock()
	defer c.mu.Unlock()
	return c.now
}

func (c *fakeClock) Advance(d time.Duration) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.now = c.now.Add(d)
}

func TestListStampsValidation(t *testing.T) {
	t.Parallel()
	store := handler.NewStampStore(handler.NewFakeStampFetcher(nil), handler.StampStoreConfig{})
	e := testRouterWithStamps(nil, store)

	// 401: 未認証
	apiRequest(t, e, http.MethodGet, "/api/stamps", "", "", http.StatusUnauthorized)

	// 400: 不正なクエリパラメータ
	for _, path := range []string{
		"/api/stamps?query=",
		"/api/stamps?query=%20%20",
		"/api/stamps?query=" + strings.Repeat("a", 33),
		"/api/stamps?query=a&query=b",
		"/api/stamps?match=prefix",
		"/api/stamps?match=partial",
		"/api/stamps?query=go&match=",
		"/api/stamps?query=go&match=exact",
		"/api/stamps?query=go&match=prefix&match=partial",
		"/api/stamps?limit=",
		"/api/stamps?limit=0",
		"/api/stamps?limit=51",
		"/api/stamps?limit=abc",
		"/api/stamps?limit=1&limit=2",
		"/api/stamps?%ZZ",
	} {
		apiRequest(t, e, http.MethodGet, path, alice, "", http.StatusBadRequest)
	}

	// 503: スタンプ連携が無効（nil）
	disabledRouter := testRouter(nil)
	apiRequest(t, disabledRouter, http.MethodGet, "/api/stamps", alice, "", http.StatusServiceUnavailable)
}

func TestListStampsSearchAndOrdering(t *testing.T) {
	t.Parallel()
	stamps := []handler.Stamp{
		{ID: "56BC4C03-1650-4C1A-8DB3-879CF11C14BE", Name: "go", FileID: "11111111-1111-4111-8111-111111111101"},
		{ID: "c502c794-b5d3-4816-a5a1-1584a32c2102", Name: "gopher", FileID: "11111111-1111-4111-8111-111111111102"},
		{ID: "a1b2c3d4-e5f6-4a7b-8c9d-0e1f2a3b4c5d", Name: "a_go", FileID: "11111111-1111-4111-8111-111111111103"},
		{ID: "b2c3d4e5-f6a7-4b8c-9d0e-1f2a3b4c5d6e", Name: "Go_lang", FileID: "11111111-1111-4111-8111-111111111104"},
		{ID: "c3d4e5f6-a7b8-4c9d-0e1f-2a3b4c5d6e7f", Name: "mango", FileID: "11111111-1111-4111-8111-111111111105"},
		{ID: "d4e5f6a7-b8c9-4d0e-8f1a-2b3c4d5e6f70", Name: "kusa", FileID: "11111111-1111-4111-8111-111111111106"},
	}
	// 既定 limit=10 の検証用にさらに 8 件追加（"go_extra_01" .. "go_extra_08"）
	for i := 1; i <= 8; i++ {
		stamps = append(stamps, handler.Stamp{
			ID:     fmt.Sprintf("00000000-0000-4000-8000-%012d", i),
			Name:   fmt.Sprintf("go_extra_%02d", i),
			FileID: fmt.Sprintf("22222222-2222-4222-8222-%012d", i),
		})
	}
	store := handler.NewStampStore(handler.NewFakeStampFetcher(stamps), handler.StampStoreConfig{})
	e := testRouterWithStamps(nil, store)

	// query・limit 省略時は全件を name 昇順で返し、UUID は小文字正規化される
	all := decodeResponse[handler.StampList](t, apiRequest(t, e, http.MethodGet, "/api/stamps", alice, "", http.StatusOK))
	if len(all.Items) != len(stamps) {
		t.Fatalf("len(all.Items) = %d, want %d", len(all.Items), len(stamps))
	}
	if all.Items[0].Name != "Go_lang" || all.Items[1].Name != "a_go" {
		t.Fatalf("all.Items order = %+v", all.Items[:3])
	}
	var goStamp handler.Stamp
	for _, item := range all.Items {
		if item.Name == "go" {
			goStamp = item
		}
	}
	if goStamp.ID != stampALower || goStamp.FileID != "11111111-1111-4111-8111-111111111101" {
		t.Fatalf("normalized go stamp = %+v", goStamp)
	}

	// query 省略 + limit 指定
	limited := decodeResponse[handler.StampList](t, apiRequest(t, e, http.MethodGet, "/api/stamps?limit=2", alice, "", http.StatusOK))
	if len(limited.Items) != 2 || limited.Items[0].Name != "Go_lang" || limited.Items[1].Name != "a_go" {
		t.Fatalf("limited = %+v", limited.Items)
	}

	// match 省略（既定 partial）: 完全一致 -> 前方一致 -> 部分一致（同順位内は name 昇順）、既定 limit=10
	partialDefault := decodeResponse[handler.StampList](t, apiRequest(t, e, http.MethodGet, "/api/stamps?query=%20GO%20", alice, "", http.StatusOK))
	if len(partialDefault.Items) != 10 {
		t.Fatalf("len(partialDefault.Items) = %d, want 10", len(partialDefault.Items))
	}
	wantTop := []string{"go", "Go_lang", "go_extra_01", "go_extra_02"}
	for i, want := range wantTop {
		if partialDefault.Items[i].Name != want {
			t.Fatalf("partialDefault[%d] = %q, want %q", i, partialDefault.Items[i].Name, want)
		}
	}

	// match=partial で limit=20 指定すると末尾に部分一致（a_go, mango）が来る
	partialAll := decodeResponse[handler.StampList](t, apiRequest(t, e, http.MethodGet, "/api/stamps?query=go&match=partial&limit=20", alice, "", http.StatusOK))
	gotNames := make([]string, len(partialAll.Items))
	for i, item := range partialAll.Items {
		gotNames[i] = item.Name
	}
	wantPartialAll := []string{
		"go",
		"Go_lang", "go_extra_01", "go_extra_02", "go_extra_03", "go_extra_04",
		"go_extra_05", "go_extra_06", "go_extra_07", "go_extra_08", "gopher",
		"a_go", "mango",
	}
	if !slices.Equal(gotNames, wantPartialAll) {
		t.Fatalf("partialAll = %v, want %v", gotNames, wantPartialAll)
	}

	// match=prefix は前方一致のみ（name 昇順）
	prefix := decodeResponse[handler.StampList](t, apiRequest(t, e, http.MethodGet, "/api/stamps?query=go&match=prefix&limit=20", alice, "", http.StatusOK))
	gotPrefix := make([]string, len(prefix.Items))
	for i, item := range prefix.Items {
		gotPrefix[i] = item.Name
	}
	wantPrefix := []string{
		"Go_lang", "go", "go_extra_01", "go_extra_02", "go_extra_03", "go_extra_04",
		"go_extra_05", "go_extra_06", "go_extra_07", "go_extra_08", "gopher",
	}
	if !slices.Equal(gotPrefix, wantPrefix) {
		t.Fatalf("prefix = %v, want %v", gotPrefix, wantPrefix)
	}

	// 先頭の ':' などは自動除去せず、該当なしは 200 空配列
	colon := decodeResponse[handler.StampList](t, apiRequest(t, e, http.MethodGet, "/api/stamps?query=:go:", alice, "", http.StatusOK))
	if len(colon.Items) != 0 {
		t.Fatalf("colon query = %+v, want empty", colon.Items)
	}
}

func TestTraQStampFetcherAndCacheBehavior(t *testing.T) {
	t.Parallel()
	var (
		mu         sync.Mutex
		statusCode = http.StatusOK
		payload    = []handler.Stamp{
			{ID: stampAUpper, Name: "thumbsup", FileID: "11111111-1111-4111-8111-111111111101"},
		}
		calls atomic.Int32
	)
	traqServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		if r.Method != http.MethodGet || r.URL.Path != "/api/v3/stamps" {
			http.Error(w, "unexpected path", http.StatusNotFound)
			return
		}
		if got := r.Header.Get("Authorization"); got != "Bearer test-bot-token" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		mu.Lock()
		code := statusCode
		items := slices.Clone(payload)
		mu.Unlock()
		if code != http.StatusOK {
			http.Error(w, "upstream error", code)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(items)
	}))
	defer traqServer.Close()

	clock := newFakeClock(time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC))
	fetcher := handler.NewHTTPTraQStampFetcher(traqServer.URL+"/api/v3", "test-bot-token", traqServer.Client())
	store := handler.NewStampStore(fetcher, handler.StampStoreConfig{
		TTL:          10 * time.Minute,
		MissCooldown: 30 * time.Second,
		Now:          clock.Now,
	})
	e := testRouterWithStamps(nil, store)

	// 1. 初回取得（1回目のフェッチ）
	list := decodeResponse[handler.StampList](t, apiRequest(t, e, http.MethodGet, "/api/stamps", alice, "", http.StatusOK))
	if len(list.Items) != 1 || list.Items[0].ID != stampALower || calls.Load() != 1 {
		t.Fatalf("first list = %+v, calls = %d", list.Items, calls.Load())
	}

	// 2. TTL 内は再フェッチしない
	clock.Advance(5 * time.Second)
	list = decodeResponse[handler.StampList](t, apiRequest(t, e, http.MethodGet, "/api/stamps", alice, "", http.StatusOK))
	if len(list.Items) != 1 || calls.Load() != 1 {
		t.Fatalf("cached list = %+v, calls = %d", list.Items, calls.Load())
	}

	// 3. traQ 側に新スタンプを追加
	mu.Lock()
	payload = append(payload, handler.Stamp{
		ID: stampBLower, Name: "tada", FileID: "11111111-1111-4111-8111-111111111102",
	})
	mu.Unlock()

	// クールダウン内（5秒経過 < 30秒）はキャッシュミスでも再フェッチしない
	exists, err := store.Exists(context.Background(), stampBLower)
	if err != nil || exists || calls.Load() != 1 {
		t.Fatalf("exists in cooldown = (%v, %v), calls = %d", exists, err, calls.Load())
	}

	// クールダウン経過後（さらに30秒経過）はキャッシュミス時に 1 回再フェッチして見つかる
	clock.Advance(30 * time.Second)
	exists, err = store.Exists(context.Background(), stampBLower)
	if err != nil || !exists || calls.Load() != 2 {
		t.Fatalf("exists after cooldown = (%v, %v), calls = %d", exists, err, calls.Load())
	}

	// 4. TTL 経過後に traQ API が 500 になっても、取得済みキャッシュ（stale）を返して継続する
	mu.Lock()
	statusCode = http.StatusInternalServerError
	mu.Unlock()
	clock.Advance(11 * time.Minute)
	stale := decodeResponse[handler.StampList](t, apiRequest(t, e, http.MethodGet, "/api/stamps", alice, "", http.StatusOK))
	if len(stale.Items) != 2 || calls.Load() != 3 {
		t.Fatalf("stale fallback = %+v, calls = %d", stale.Items, calls.Load())
	}

	// 5. キャッシュが一度も取得できていない状態で traQ API が失敗した場合は 503
	freshStore := handler.NewStampStore(fetcher, handler.StampStoreConfig{Now: clock.Now})
	freshRouter := testRouterWithStamps(nil, freshStore)
	apiRequest(t, freshRouter, http.MethodGet, "/api/stamps", alice, "", http.StatusServiceUnavailable)
}

func TestAnswerStampsExistenceCheckWithMySQL(t *testing.T) {
	db, _ := startTestDatabase(t)

	var (
		mu         sync.Mutex
		statusCode = http.StatusOK
		payload    = []handler.Stamp{
			{ID: stampALower, Name: "thumbsup", FileID: "11111111-1111-4111-8111-111111111101"},
		}
	)
	traqServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		code := statusCode
		items := slices.Clone(payload)
		mu.Unlock()
		if code != http.StatusOK {
			http.Error(w, "upstream error", code)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(items)
	}))
	defer traqServer.Close()

	clock := newFakeClock(time.Date(2026, 12, 16, 12, 0, 0, 0, time.UTC))
	fetcher := handler.NewHTTPTraQStampFetcher(traqServer.URL, "token", traqServer.Client())
	store := handler.NewStampStore(fetcher, handler.StampStoreConfig{
		TTL:          10 * time.Minute,
		MissCooldown: 30 * time.Second,
		Now:          clock.Now,
	})
	e := testRouterWithStamps(db, store)

	q := postQuestion(t, e, alice, `{"title":"スタンプ確認","body":"本文","category":"SysAd"}`)
	ans := decodeResponse[handler.Answer](t, apiRequest(t, e, http.MethodPost, fmt.Sprintf("/api/questions/%d/answers", q.ID), bob, `{"body":"回答"}`, http.StatusCreated))

	// 存在するスタンプ（大文字 UUID）は 200
	added := decodeResponse[handler.AnswerReactions](t, apiRequest(t, e, http.MethodPost, fmt.Sprintf("/api/answers/%d/stamps/%s", ans.ID, stampAUpper), alice, "", http.StatusOK))
	if len(added.Stamps) != 1 || added.Stamps[0].StampID != stampALower {
		t.Fatalf("added = %+v", added)
	}

	// UUID 形式は正しいが traQ に存在しないスタンプは 404
	apiRequest(t, e, http.MethodPost, fmt.Sprintf("/api/answers/%d/stamps/%s", ans.ID, stampBLower), alice, "", http.StatusNotFound)

	// traQ 側にスタンプが追加された後、クールダウン経過すれば POST が 200 になる
	mu.Lock()
	payload = append(payload, handler.Stamp{
		ID: stampBLower, Name: "tada", FileID: "11111111-1111-4111-8111-111111111102",
	})
	mu.Unlock()
	clock.Advance(31 * time.Second)
	addedB := decodeResponse[handler.AnswerReactions](t, apiRequest(t, e, http.MethodPost, fmt.Sprintf("/api/answers/%d/stamps/%s", ans.ID, stampBLower), alice, "", http.StatusOK))
	if len(addedB.Stamps) != 2 {
		t.Fatalf("addedB = %+v", addedB)
	}

	// traQ 側でスタンプが削除されても DELETE は存在確認を行わず 200 で取り消せる
	mu.Lock()
	payload = []handler.Stamp{
		{ID: stampALower, Name: "thumbsup", FileID: "11111111-1111-4111-8111-111111111101"},
	}
	mu.Unlock()
	clock.Advance(11 * time.Minute)
	removedB := decodeResponse[handler.AnswerReactions](t, apiRequest(t, e, http.MethodDelete, fmt.Sprintf("/api/answers/%d/stamps/%s", ans.ID, stampBLower), alice, "", http.StatusOK))
	if len(removedB.Stamps) != 1 || removedB.Stamps[0].StampID != stampALower {
		t.Fatalf("removedB = %+v", removedB)
	}

	// キャッシュ未取得かつ traQ 障害時: POST は 503、DELETE は存在確認しないため 200
	mu.Lock()
	statusCode = http.StatusServiceUnavailable
	mu.Unlock()
	brokenStore := handler.NewStampStore(fetcher, handler.StampStoreConfig{Now: clock.Now})
	brokenRouter := testRouterWithStamps(db, brokenStore)
	apiRequest(t, brokenRouter, http.MethodPost, fmt.Sprintf("/api/answers/%d/stamps/%s", ans.ID, stampALower), bob, "", http.StatusServiceUnavailable)
	removedA := decodeResponse[handler.AnswerReactions](t, apiRequest(t, brokenRouter, http.MethodDelete, fmt.Sprintf("/api/answers/%d/stamps/%s", ans.ID, stampALower), alice, "", http.StatusOK))
	if len(removedA.Stamps) != 0 {
		t.Fatalf("removedA = %+v", removedA)
	}
}
