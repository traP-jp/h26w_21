package handler_test

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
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
		{ID: "56BC4C03-1650-4C1A-8DB3-879CF11C14BE", Name: "go"},
		{ID: "c502c794-b5d3-4816-a5a1-1584a32c2102", Name: "gopher"},
		{ID: "a1b2c3d4-e5f6-4a7b-8c9d-0e1f2a3b4c5d", Name: "a_go"},
		{ID: "b2c3d4e5-f6a7-4b8c-9d0e-1f2a3b4c5d6e", Name: "Go_lang"},
		{ID: "c3d4e5f6-a7b8-4c9d-0e1f-2a3b4c5d6e7f", Name: "mango"},
		{ID: "d4e5f6a7-b8c9-4d0e-8f1a-2b3c4d5e6f70", Name: "kusa"},
	}
	// 既定 limit=10 の検証用にさらに 8 件追加（"go_extra_01" .. "go_extra_08"）
	for i := 1; i <= 8; i++ {
		stamps = append(stamps, handler.Stamp{
			ID:   fmt.Sprintf("00000000-0000-4000-8000-%012d", i),
			Name: fmt.Sprintf("go_extra_%02d", i),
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
	if goStamp.ID != stampALower {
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
			{ID: stampAUpper, Name: "thumbsup"},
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
		ID: stampBLower, Name: "tada",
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

	// 4. TTL 経過後に traQ API が 500 になっても、取得済みキャッシュ（stale）を返して継続し、
	//    クールダウン中は後続リクエストで再フェッチを繰り返さない
	mu.Lock()
	statusCode = http.StatusInternalServerError
	mu.Unlock()
	clock.Advance(11 * time.Minute)
	stale := decodeResponse[handler.StampList](t, apiRequest(t, e, http.MethodGet, "/api/stamps", alice, "", http.StatusOK))
	if len(stale.Items) != 2 || calls.Load() != 3 {
		t.Fatalf("stale fallback = %+v, calls = %d", stale.Items, calls.Load())
	}
	clock.Advance(10 * time.Second)
	staleAgain := decodeResponse[handler.StampList](t, apiRequest(t, e, http.MethodGet, "/api/stamps", alice, "", http.StatusOK))
	if len(staleAgain.Items) != 2 || calls.Load() != 3 {
		t.Fatalf("stale during cooldown should not refetch: items = %+v, calls = %d", staleAgain.Items, calls.Load())
	}
	// クールダウン経過後は再びリフレッシュを試みる
	clock.Advance(25 * time.Second)
	staleAfterCooldown := decodeResponse[handler.StampList](t, apiRequest(t, e, http.MethodGet, "/api/stamps", alice, "", http.StatusOK))
	if len(staleAfterCooldown.Items) != 2 || calls.Load() != 4 {
		t.Fatalf("stale after cooldown should retry once: items = %+v, calls = %d", staleAfterCooldown.Items, calls.Load())
	}

	// 5. キャッシュが一度も取得できていない状態で traQ API が失敗した場合は 503
	freshStore := handler.NewStampStore(fetcher, handler.StampStoreConfig{Now: clock.Now})
	freshRouter := testRouterWithStamps(nil, freshStore)
	apiRequest(t, freshRouter, http.MethodGet, "/api/stamps", alice, "", http.StatusServiceUnavailable)
}

func TestStampStoreConcurrencyAndNormalization(t *testing.T) {
	t.Parallel()
	var calls atomic.Int32
	traqServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		calls.Add(1)
		time.Sleep(20 * time.Millisecond)
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode([]handler.Stamp{
			{ID: "", Name: "empty_id"},
			{ID: "00000000-0000-4000-8000-000000000001", Name: ""},
			{ID: stampBLower, Name: "same"},
			{ID: stampAUpper, Name: "same"},
			{ID: stampALower, Name: "duplicate_ignored"},
		})
	}))
	defer traqServer.Close()

	fetcher := handler.NewHTTPTraQStampFetcher(" "+traqServer.URL+" ", " tok ", traqServer.Client())
	store := handler.NewStampStore(fetcher, handler.StampStoreConfig{})

	const workers = 16
	var wg sync.WaitGroup
	errs := make(chan error, workers)
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			items, err := store.List(context.Background())
			if err != nil {
				errs <- err
				return
			}
			if len(items) != 2 || items[0].ID != stampALower || items[1].ID != stampBLower {
				errs <- fmt.Errorf("unexpected items: %+v", items)
				return
			}
			// 返却スライスの破壊がキャッシュ本体に影響しないことを確認
			items[0].Name = "mutated"
		}()
	}
	wg.Wait()
	close(errs)
	for err := range errs {
		t.Fatal(err)
	}
	if calls.Load() != 1 {
		t.Fatalf("concurrent fetch calls = %d, want 1", calls.Load())
	}
	after, err := store.List(context.Background())
	if err != nil || after[0].Name != "same" {
		t.Fatalf("cache mutated or err = (%+v, %v)", after, err)
	}
}

func TestAnswerStampsExistenceCheckWithMySQL(t *testing.T) {
	db, _ := startTestDatabase(t)

	var (
		mu         sync.Mutex
		statusCode = http.StatusOK
		payload    = []handler.Stamp{
			{ID: stampALower, Name: "thumbsup"},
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

	q := postQuestion(t, e, alice, `{"title":"スタンプ確認","body":"本文","category":"programming"}`)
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
		ID: stampBLower, Name: "tada",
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
		{ID: stampALower, Name: "thumbsup"},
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

func TestQuestionStampsExistenceCheckWithMySQL(t *testing.T) {
	db, _ := startTestDatabase(t)

	var (
		mu         sync.Mutex
		statusCode = http.StatusOK
		payload    = []handler.Stamp{
			{ID: stampALower, Name: "thumbsup"},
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

	q := postQuestion(t, e, alice, `{"title":"質問スタンプ確認","body":"本文","category":"programming"}`)

	// 存在するスタンプ（大文字 UUID）は 200
	added := decodeResponse[handler.QuestionReactions](t, apiRequest(t, e, http.MethodPost, fmt.Sprintf("/api/questions/%d/stamps/%s", q.ID, stampAUpper), alice, "", http.StatusOK))
	if len(added.Stamps) != 1 || added.Stamps[0].StampID != stampALower {
		t.Fatalf("added = %+v", added)
	}

	// UUID 形式は正しいが traQ に存在しないスタンプは 404
	apiRequest(t, e, http.MethodPost, fmt.Sprintf("/api/questions/%d/stamps/%s", q.ID, stampBLower), alice, "", http.StatusNotFound)

	// traQ 側にスタンプが追加された後、クールダウン経過すれば POST が 200 になる
	mu.Lock()
	payload = append(payload, handler.Stamp{
		ID: stampBLower, Name: "tada",
	})
	mu.Unlock()
	clock.Advance(31 * time.Second)
	addedB := decodeResponse[handler.QuestionReactions](t, apiRequest(t, e, http.MethodPost, fmt.Sprintf("/api/questions/%d/stamps/%s", q.ID, stampBLower), alice, "", http.StatusOK))
	if len(addedB.Stamps) != 2 {
		t.Fatalf("addedB = %+v", addedB)
	}

	// traQ 側でスタンプが削除されても DELETE は存在確認を行わず 200 で取り消せる
	mu.Lock()
	payload = []handler.Stamp{
		{ID: stampALower, Name: "thumbsup"},
	}
	mu.Unlock()
	clock.Advance(11 * time.Minute)
	removedB := decodeResponse[handler.QuestionReactions](t, apiRequest(t, e, http.MethodDelete, fmt.Sprintf("/api/questions/%d/stamps/%s", q.ID, stampBLower), alice, "", http.StatusOK))
	if len(removedB.Stamps) != 1 || removedB.Stamps[0].StampID != stampALower {
		t.Fatalf("removedB = %+v", removedB)
	}

	// キャッシュ未取得かつ traQ 障害時: POST は 503、DELETE は存在確認しないため 200
	mu.Lock()
	statusCode = http.StatusServiceUnavailable
	mu.Unlock()
	brokenStore := handler.NewStampStore(fetcher, handler.StampStoreConfig{Now: clock.Now})
	brokenRouter := testRouterWithStamps(db, brokenStore)
	apiRequest(t, brokenRouter, http.MethodPost, fmt.Sprintf("/api/questions/%d/stamps/%s", q.ID, stampALower), bob, "", http.StatusServiceUnavailable)
	removedA := decodeResponse[handler.QuestionReactions](t, apiRequest(t, brokenRouter, http.MethodDelete, fmt.Sprintf("/api/questions/%d/stamps/%s", q.ID, stampALower), alice, "", http.StatusOK))
	if len(removedA.Stamps) != 0 {
		t.Fatalf("removedA = %+v", removedA)
	}
}

func TestGetStampImage(t *testing.T) {
	t.Parallel()
	imageBytes := []byte{
		0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a,
		0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52,
	}
	var (
		mu          sync.Mutex
		statusCode  = http.StatusOK
		contentType = "image/png"
		bodyBytes   = imageBytes
	)
	traqServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer img-token" {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		mu.Lock()
		code := statusCode
		ct := contentType
		body := bodyBytes
		mu.Unlock()
		if code != http.StatusOK {
			http.Error(w, "upstream error", code)
			return
		}
		if r.Method == http.MethodGet && r.URL.Path == "/api/v3/stamps/"+stampALower+"/image" {
			if ct != "" {
				w.Header().Set("Content-Type", ct)
			} else {
				// Go の自動 Content-Type 検出を止めてヘッダー欠落を再現する
				w.Header()["Content-Type"] = nil
			}
			_, _ = w.Write(body)
			return
		}
		http.Error(w, "not found", http.StatusNotFound)
	}))
	defer traqServer.Close()

	fetcher := handler.NewHTTPTraQStampFetcher(traqServer.URL+"/api/v3", "img-token", traqServer.Client())
	newRouter := func() *echo.Echo {
		return testRouterWithStamps(nil, handler.NewStampStore(fetcher, handler.StampStoreConfig{}))
	}
	e := newRouter()

	// 401: 未認証
	apiRequest(t, e, http.MethodGet, "/api/stamps/"+stampALower+"/image", "", "", http.StatusUnauthorized)

	// 400: 不正な stampId
	apiRequest(t, e, http.MethodGet, "/api/stamps/not-a-uuid/image", alice, "", http.StatusBadRequest)

	// 503: スタンプ連携無効
	disabledRouter := testRouter(nil)
	apiRequest(t, disabledRouter, http.MethodGet, "/api/stamps/"+stampALower+"/image", alice, "", http.StatusServiceUnavailable)

	// 200: 大文字 UUID でも小文字正規化して中継し、キャッシュ・セキュリティヘッダーを返す
	req := httptest.NewRequest(http.MethodGet, "/api/stamps/"+stampAUpper+"/image", nil)
	req.Header.Set(handler.HeaderForwardedUser, alice)
	res := httptest.NewRecorder()
	e.ServeHTTP(res, req)
	if res.Code != http.StatusOK {
		t.Fatalf("GET stamp image status = %d, want 200: %s", res.Code, res.Body)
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
	if got := res.Header().Get(echo.HeaderContentType); got != "image/png" {
		t.Fatalf("Content-Type = %q, want image/png", got)
	}
	if !bytes.Equal(res.Body.Bytes(), imageBytes) {
		t.Fatalf("body = %x, want %x", res.Body.Bytes(), imageBytes)
	}
	etag := res.Header().Get("ETag")
	if etag == "" || !strings.HasPrefix(etag, `"`) || !strings.HasSuffix(etag, `"`) {
		t.Fatalf("ETag = %q, want quoted non-empty ETag", etag)
	}

	// 304: If-None-Match が一致する場合は空ボディで 304 Not Modified を返し、Cache-Control と ETag を維持する
	req304 := httptest.NewRequest(http.MethodGet, "/api/stamps/"+stampAUpper+"/image", nil)
	req304.Header.Set(handler.HeaderForwardedUser, alice)
	req304.Header.Set("If-None-Match", etag)
	res304 := httptest.NewRecorder()
	e.ServeHTTP(res304, req304)
	if res304.Code != http.StatusNotModified {
		t.Fatalf("If-None-Match matching status = %d, want 304", res304.Code)
	}
	if res304.Body.Len() != 0 {
		t.Fatalf("304 body len = %d, want 0", res304.Body.Len())
	}
	if got := res304.Header().Get(echo.HeaderCacheControl); got != "private, max-age=86400" {
		t.Fatalf("304 Cache-Control = %q, want private, max-age=86400", got)
	}
	if got := res304.Header().Get("ETag"); got != etag {
		t.Fatalf("304 ETag = %q, want %q", got, etag)
	}

	// 200: If-None-Match が不一致の場合は通常どおり 200 OK で画像バイナリを返す
	reqMismatch := httptest.NewRequest(http.MethodGet, "/api/stamps/"+stampAUpper+"/image", nil)
	reqMismatch.Header.Set(handler.HeaderForwardedUser, alice)
	reqMismatch.Header.Set("If-None-Match", `"different-etag"`)
	resMismatch := httptest.NewRecorder()
	e.ServeHTTP(resMismatch, reqMismatch)
	if resMismatch.Code != http.StatusOK || !bytes.Equal(resMismatch.Body.Bytes(), imageBytes) {
		t.Fatalf("If-None-Match mismatch = (%d, len=%d), want (200, %d)", resMismatch.Code, resMismatch.Body.Len(), len(imageBytes))
	}

	// 200: Content-Type 欠落時はバイナリから PNG を検出して返す
	mu.Lock()
	contentType = ""
	mu.Unlock()
	resNoCT := httptest.NewRecorder()
	newRouter().ServeHTTP(resNoCT, req)
	if resNoCT.Code != http.StatusOK || resNoCT.Header().Get(echo.HeaderContentType) != "image/png" {
		t.Fatalf("missing Content-Type fallback = (%d, %q)", resNoCT.Code, resNoCT.Header().Get(echo.HeaderContentType))
	}

	// 200: Unicode スタンプ等で traQ が返す image/svg+xml も CSP sandbox 付きで中継できる
	mu.Lock()
	contentType = "image/svg+xml"
	bodyBytes = []byte("<svg></svg>")
	mu.Unlock()
	resSVG := httptest.NewRecorder()
	newRouter().ServeHTTP(resSVG, req)
	if resSVG.Code != http.StatusOK || resSVG.Header().Get(echo.HeaderContentType) != "image/svg+xml" ||
		resSVG.Header().Get("Content-Security-Policy") != "default-src 'none'; sandbox" {
		t.Fatalf("svg response = (%d, %q, csp=%q)", resSVG.Code, resSVG.Header().Get(echo.HeaderContentType), resSVG.Header().Get("Content-Security-Policy"))
	}

	// 503: 非許可 Content-Type（HTML）、空ボディ、4 MiB 超過は拒否され、エラー時は no-store を維持
	for _, tc := range []struct {
		name string
		ct   string
		body []byte
	}{
		{name: "html", ct: "text/html; charset=utf-8", body: []byte("<html></html>")},
		{name: "empty", ct: "image/png", body: nil},
		{name: "too_large", ct: "image/png", body: bytes.Repeat([]byte{0x01}, (4<<20)+1)},
	} {
		mu.Lock()
		contentType = tc.ct
		bodyBytes = tc.body
		mu.Unlock()
		errRes := apiRequest(t, newRouter(), http.MethodGet, "/api/stamps/"+stampALower+"/image", alice, "", http.StatusServiceUnavailable)
		if got := errRes.Header().Get(echo.HeaderCacheControl); got != "private, no-store" {
			t.Fatalf("%s Cache-Control = %q, want private, no-store", tc.name, got)
		}
	}

	// 状態を戻して 404: 存在しないスタンプ（エラー時は no-store）
	mu.Lock()
	contentType = "image/png"
	bodyBytes = imageBytes
	mu.Unlock()
	notFoundRes := apiRequest(t, newRouter(), http.MethodGet, "/api/stamps/"+stampBLower+"/image", alice, "", http.StatusNotFound)
	if got := notFoundRes.Header().Get(echo.HeaderCacheControl); got != "private, no-store" {
		t.Fatalf("404 Cache-Control = %q, want private, no-store", got)
	}

	// 503: traQ 側エラー
	mu.Lock()
	statusCode = http.StatusInternalServerError
	mu.Unlock()
	apiRequest(t, newRouter(), http.MethodGet, "/api/stamps/"+stampALower+"/image", alice, "", http.StatusServiceUnavailable)

	// fake プロバイダでも存在するスタンプは PNG、存在しないスタンプは 404 を返す
	fakeRouter := testRouterWithStamps(nil, handler.NewStampStore(handler.NewFakeStampFetcher(nil), handler.StampStoreConfig{}))
	fakeReq := httptest.NewRequest(http.MethodGet, "/api/stamps/"+stampALower+"/image", nil)
	fakeReq.Header.Set(handler.HeaderForwardedUser, alice)
	fakeRes := httptest.NewRecorder()
	fakeRouter.ServeHTTP(fakeRes, fakeReq)
	if fakeRes.Code != http.StatusOK || fakeRes.Header().Get(echo.HeaderContentType) != "image/png" || fakeRes.Body.Len() == 0 {
		t.Fatalf("fake image response = (%d, %q, len=%d)", fakeRes.Code, fakeRes.Header().Get(echo.HeaderContentType), fakeRes.Body.Len())
	}
	apiRequest(t, fakeRouter, http.MethodGet, "/api/stamps/00000000-0000-4000-8000-000000000000/image", alice, "", http.StatusNotFound)
}

type stubStampFetcher struct {
	fn func(ctx context.Context) ([]handler.Stamp, error)
}

func (s *stubStampFetcher) FetchStamps(ctx context.Context) ([]handler.Stamp, error) {
	return s.fn(ctx)
}

func (s *stubStampFetcher) FetchStampImage(_ context.Context, _ string) (handler.StampImage, error) {
	return handler.StampImage{}, handler.ErrStampNotFound
}

func TestStampStoreInitialCooldown(t *testing.T) {
	t.Parallel()

	var fetchCalls atomic.Int32
	shouldFail := atomic.Bool{}
	shouldFail.Store(true)
	fetcher := &stubStampFetcher{
		fn: func(ctx context.Context) ([]handler.Stamp, error) {
			fetchCalls.Add(1)
			if shouldFail.Load() {
				return nil, errors.New("upstream down")
			}
			return []handler.Stamp{{ID: stampALower, Name: "thumbsup"}}, nil
		},
	}

	now := time.Date(2026, 4, 1, 0, 0, 0, 0, time.UTC)
	var clockMu sync.Mutex
	store := handler.NewStampStore(fetcher, handler.StampStoreConfig{
		TTL:          time.Minute,
		MissCooldown: 30 * time.Second,
		Now: func() time.Time {
			clockMu.Lock()
			defer clockMu.Unlock()
			return now
		},
	})

	// 初回失敗直後はクールダウン中のため traQ API を再呼び出ししない
	if _, err := store.List(context.Background()); !errors.Is(err, handler.ErrStampServiceUnavailable) {
		t.Fatalf("first List err = %v, want ErrStampServiceUnavailable", err)
	}
	if _, err := store.List(context.Background()); !errors.Is(err, handler.ErrStampServiceUnavailable) {
		t.Fatalf("second List during cooldown err = %v, want ErrStampServiceUnavailable", err)
	}
	if got := fetchCalls.Load(); got != 1 {
		t.Fatalf("fetchCalls during initial cooldown = %d, want 1", got)
	}

	// クールダウン経過後は再試行して取得できる
	clockMu.Lock()
	now = now.Add(31 * time.Second)
	clockMu.Unlock()
	shouldFail.Store(false)

	stamps, err := store.List(context.Background())
	if err != nil || len(stamps) != 1 || stamps[0].ID != stampALower {
		t.Fatalf("List after cooldown = (%+v, %v), want 1 stamp", stamps, err)
	}
}

func TestStampImageCacheBehavior(t *testing.T) {
	t.Parallel()

	const (
		stampCLower = "a1b2c3d4-e5f6-4a7b-8c9d-0e1f2a3b4c5d"
		stampDLower = "b2c3d4e5-f6a7-4b8c-9d0e-1f2a3b4c5d6e"
	)
	type traQStamp struct {
		ID     string `json:"id"`
		Name   string `json:"name"`
		FileID string `json:"fileId"`
	}

	type testEnv struct {
		mu         sync.Mutex
		stampsList []traQStamp
		images     map[string][]byte
		imageCalls map[string]int
		clock      *fakeClock
		store      *handler.StampStore
	}

	newEnv := func(t *testing.T, maxBytes int, ttl time.Duration) *testEnv {
		t.Helper()
		env := &testEnv{
			stampsList: []traQStamp{
				{ID: stampALower, Name: "a", FileID: "file-a-1"},
				{ID: stampBLower, Name: "b", FileID: "file-b-1"},
				{ID: stampCLower, Name: "c", FileID: "file-c-1"},
			},
			images: map[string][]byte{
				stampALower: []byte("img-a-v1"), // 8 bytes
				stampBLower: []byte("img-b-v1"), // 8 bytes
				stampCLower: []byte("img-c-v1"), // 8 bytes
			},
			imageCalls: map[string]int{},
			clock:      newFakeClock(time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)),
		}
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			env.mu.Lock()
			defer env.mu.Unlock()
			if r.URL.Path == "/api/v3/stamps" {
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(env.stampsList)
				return
			}
			for id, body := range env.images {
				if r.URL.Path == "/api/v3/stamps/"+id+"/image" {
					env.imageCalls[id]++
					w.Header().Set("Content-Type", "image/png")
					_, _ = w.Write(body)
					return
				}
			}
			http.Error(w, "not found", http.StatusNotFound)
		}))
		t.Cleanup(srv.Close)

		fetcher := handler.NewHTTPTraQStampFetcher(srv.URL+"/api/v3", "token", srv.Client())
		env.store = handler.NewStampStore(fetcher, handler.StampStoreConfig{
			TTL:                10 * time.Minute,
			ImageCacheTTL:      ttl,
			ImageCacheMaxBytes: maxBytes,
			Now:                env.clock.Now,
		})
		return env
	}

	getCalls := func(env *testEnv, id string) int {
		env.mu.Lock()
		defer env.mu.Unlock()
		return env.imageCalls[id]
	}

	t.Run("キャッシュヒットと返却スライスの不変性", func(t *testing.T) {
		t.Parallel()
		env := newEnv(t, 64, 1*time.Hour)

		img1, err := env.store.FetchImage(context.Background(), stampALower)
		if err != nil || string(img1.Body) != "img-a-v1" || getCalls(env, stampALower) != 1 {
			t.Fatalf("first fetch = (%q, %v), calls=%d", img1.Body, err, getCalls(env, stampALower))
		}
		img1.Body[0] = 'X'

		img2, err := env.store.FetchImage(context.Background(), stampALower)
		if err != nil || string(img2.Body) != "img-a-v1" || getCalls(env, stampALower) != 1 {
			t.Fatalf("cached fetch = (%q, %v), calls=%d", img2.Body, err, getCalls(env, stampALower))
		}
	})

	t.Run("LRU追い出し", func(t *testing.T) {
		t.Parallel()
		// 最大 16 バイト（8 バイトの画像 2 件まで収まる）
		env := newEnv(t, 16, 1*time.Hour)

		// A -> B の順に入れ、A を再参照してから C を入れると B が追い出される
		if _, err := env.store.FetchImage(context.Background(), stampALower); err != nil {
			t.Fatalf("fetch A: %v", err)
		}
		if _, err := env.store.FetchImage(context.Background(), stampBLower); err != nil {
			t.Fatalf("fetch B: %v", err)
		}
		if _, err := env.store.FetchImage(context.Background(), stampALower); err != nil {
			t.Fatalf("touch A: %v", err)
		}
		if _, err := env.store.FetchImage(context.Background(), stampCLower); err != nil {
			t.Fatalf("fetch C: %v", err)
		}
		if _, err := env.store.FetchImage(context.Background(), stampALower); err != nil {
			t.Fatalf("fetch A after C: %v", err)
		}
		if getCalls(env, stampALower) != 1 {
			t.Fatalf("A should stay cached, calls=%d", getCalls(env, stampALower))
		}
		if _, err := env.store.FetchImage(context.Background(), stampBLower); err != nil {
			t.Fatalf("fetch B after eviction: %v", err)
		}
		if getCalls(env, stampBLower) != 2 {
			t.Fatalf("B should have been evicted and refetched, calls=%d", getCalls(env, stampBLower))
		}
	})

	t.Run("一覧リフレッシュでのfileId変更と削除による無効化", func(t *testing.T) {
		t.Parallel()
		env := newEnv(t, 64, 1*time.Hour)

		if _, err := env.store.List(context.Background()); err != nil {
			t.Fatalf("initial List: %v", err)
		}
		// A, B, C すべてをキャッシュに載せる
		for _, id := range []string{stampALower, stampBLower, stampCLower} {
			if _, err := env.store.FetchImage(context.Background(), id); err != nil {
				t.Fatalf("warm %s: %v", id, err)
			}
		}

		// A は fileId 変更、B は変更なし、C は削除
		env.mu.Lock()
		env.stampsList = []traQStamp{
			{ID: stampALower, Name: "a", FileID: "file-a-2"},
			{ID: stampBLower, Name: "b", FileID: "file-b-1"},
		}
		env.images[stampALower] = []byte("img-a-v2")
		delete(env.images, stampCLower)
		env.mu.Unlock()

		env.clock.Advance(11 * time.Minute)
		if _, err := env.store.List(context.Background()); err != nil {
			t.Fatalf("refresh List: %v", err)
		}

		imgA, err := env.store.FetchImage(context.Background(), stampALower)
		if err != nil || string(imgA.Body) != "img-a-v2" || getCalls(env, stampALower) != 2 {
			t.Fatalf("A after fileId change = (%q, %v), calls=%d", imgA.Body, err, getCalls(env, stampALower))
		}
		imgB, err := env.store.FetchImage(context.Background(), stampBLower)
		if err != nil || string(imgB.Body) != "img-b-v1" || getCalls(env, stampBLower) != 1 {
			t.Fatalf("B should stay cached = (%q, %v), calls=%d", imgB.Body, err, getCalls(env, stampBLower))
		}
		if _, err := env.store.FetchImage(context.Background(), stampCLower); !errors.Is(err, handler.ErrStampNotFound) {
			t.Fatalf("deleted C err = %v, want ErrStampNotFound", err)
		}
	})

	t.Run("TTL経過後の再取得", func(t *testing.T) {
		t.Parallel()
		env := newEnv(t, 64, 1*time.Hour)

		if _, err := env.store.FetchImage(context.Background(), stampALower); err != nil {
			t.Fatalf("first fetch: %v", err)
		}
		env.clock.Advance(1 * time.Hour)
		if _, err := env.store.FetchImage(context.Background(), stampALower); err != nil {
			t.Fatalf("fetch after TTL: %v", err)
		}
		if getCalls(env, stampALower) != 2 {
			t.Fatalf("calls after TTL = %d, want 2", getCalls(env, stampALower))
		}
	})

	t.Run("404はキャッシュされない", func(t *testing.T) {
		t.Parallel()
		env := newEnv(t, 64, 1*time.Hour)

		if _, err := env.store.FetchImage(context.Background(), stampDLower); !errors.Is(err, handler.ErrStampNotFound) {
			t.Fatalf("missing D err = %v, want ErrStampNotFound", err)
		}
		env.mu.Lock()
		env.images[stampDLower] = []byte("img-d-v1")
		env.mu.Unlock()

		imgD, err := env.store.FetchImage(context.Background(), stampDLower)
		if err != nil || string(imgD.Body) != "img-d-v1" {
			t.Fatalf("added D = (%q, %v), want img-d-v1", imgD.Body, err)
		}
	})

	t.Run("上限超過画像はキャッシュされない", func(t *testing.T) {
		t.Parallel()
		env := newEnv(t, 16, 1*time.Hour)

		env.mu.Lock()
		env.images[stampCLower] = bytes.Repeat([]byte("Z"), 20)
		env.mu.Unlock()

		for range 2 {
			img, err := env.store.FetchImage(context.Background(), stampCLower)
			if err != nil || len(img.Body) != 20 {
				t.Fatalf("oversized image = (len=%d, %v)", len(img.Body), err)
			}
		}
		if getCalls(env, stampCLower) != 2 {
			t.Fatalf("oversized image should not be cached, calls=%d", getCalls(env, stampCLower))
		}
	})

	t.Run("取得中の無効化レースで古い画像がキャッシュに残らない", func(t *testing.T) {
		t.Parallel()

		var (
			mu          sync.Mutex
			stampsList  = []traQStamp{{ID: stampALower, Name: "a", FileID: "file-a-1"}}
			imageBody   = []byte("img-a-v1")
			firstFetch  = true
			fetchCalled = make(chan struct{})
			releaseOld  = make(chan struct{})
		)
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/api/v3/stamps" {
				mu.Lock()
				list := slices.Clone(stampsList)
				mu.Unlock()
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(list)
				return
			}
			if r.URL.Path == "/api/v3/stamps/"+stampALower+"/image" {
				mu.Lock()
				isFirst := firstFetch
				firstFetch = false
				body := slices.Clone(imageBody)
				mu.Unlock()
				if isFirst {
					close(fetchCalled)
					<-releaseOld
				}
				w.Header().Set("Content-Type", "image/png")
				_, _ = w.Write(body)
				return
			}
			http.Error(w, "not found", http.StatusNotFound)
		}))
		defer srv.Close()

		clock := newFakeClock(time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC))
		fetcher := handler.NewHTTPTraQStampFetcher(srv.URL+"/api/v3", "token", srv.Client())
		store := handler.NewStampStore(fetcher, handler.StampStoreConfig{
			TTL:           10 * time.Minute,
			ImageCacheTTL: 1 * time.Hour,
			Now:           clock.Now,
		})

		if _, err := store.List(context.Background()); err != nil {
			t.Fatalf("initial List: %v", err)
		}

		// 古い画像の取得を開始し、上流応答待ちの間に一覧リフレッシュで fileId を変更する
		oldDone := make(chan struct{})
		go func() {
			defer close(oldDone)
			_, _ = store.FetchImage(context.Background(), stampALower)
		}()
		<-fetchCalled

		mu.Lock()
		stampsList = []traQStamp{{ID: stampALower, Name: "a", FileID: "file-a-2"}}
		imageBody = []byte("img-a-v2")
		mu.Unlock()

		clock.Advance(11 * time.Minute)
		if _, err := store.List(context.Background()); err != nil {
			t.Fatalf("refresh List: %v", err)
		}

		// 古い取得が完了してもキャッシュに書き込まれず、次の取得で新しい画像が返る
		close(releaseOld)
		<-oldDone

		imgNew, err := store.FetchImage(context.Background(), stampALower)
		if err != nil || string(imgNew.Body) != "img-a-v2" {
			t.Fatalf("after in-flight invalidation = (%q, %v), want img-a-v2", imgNew.Body, err)
		}
	})
}

func TestStampImageSingleflight(t *testing.T) {
	t.Parallel()

	t.Run("既キャンセルのctxでは上流へ問い合わせない", func(t *testing.T) {
		t.Parallel()
		var calls atomic.Int32
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			calls.Add(1)
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write([]byte("png"))
		}))
		defer srv.Close()

		fetcher := handler.NewHTTPTraQStampFetcher(srv.URL+"/api/v3", "token", srv.Client())
		store := handler.NewStampStore(fetcher, handler.StampStoreConfig{})

		ctx, cancel := context.WithCancel(context.Background())
		cancel()
		if _, err := store.FetchImage(ctx, stampALower); !errors.Is(err, handler.ErrStampServiceUnavailable) {
			t.Fatalf("canceled FetchImage err = %v, want ErrStampServiceUnavailable", err)
		}
		if got := calls.Load(); got != 0 {
			t.Fatalf("upstream calls for pre-canceled ctx = %d, want 0", got)
		}
	})

	t.Run("並行取得を1リクエストにまとめ先頭キャンセルでも後続が成功する", func(t *testing.T) {
		t.Parallel()

		var (
			calls   atomic.Int32
			started = make(chan struct{}, 1)
			release = make(chan struct{})
		)
		traqServer := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			calls.Add(1)
			select {
			case started <- struct{}{}:
			default:
			}
			<-release
			w.Header().Set("Content-Type", "image/png")
			_, _ = w.Write([]byte("shared-png"))
		}))
		defer traqServer.Close()

		fetcher := handler.NewHTTPTraQStampFetcher(traqServer.URL+"/api/v3", "token", traqServer.Client())
		store := handler.NewStampStore(fetcher, handler.StampStoreConfig{})

		// 先頭リクエストが途中でキャンセルされても、release を待たずにエラーで返る
		canceledCtx, cancel := context.WithCancel(context.Background())
		canceledErrCh := make(chan error, 1)
		go func() {
			_, err := store.FetchImage(canceledCtx, stampALower)
			canceledErrCh <- err
		}()

		<-started

		const workers = 15
		var (
			wg        sync.WaitGroup
			ready     sync.WaitGroup
			errs      = make(chan error, workers)
		)
		ready.Add(workers)
		for range workers {
			wg.Add(1)
			go func() {
				defer wg.Done()
				ready.Done()
				img, err := store.FetchImage(context.Background(), stampALower)
				if err != nil {
					errs <- err
					return
				}
				if string(img.Body) != "shared-png" {
					errs <- fmt.Errorf("unexpected body: %q", img.Body)
				}
			}()
		}

		// 全 worker の goroutine が起動してから先頭をキャンセルし、release 前に即返却されることを確認
		ready.Wait()
		cancel()
		select {
		case err := <-canceledErrCh:
			if !errors.Is(err, handler.ErrStampServiceUnavailable) {
				t.Fatalf("canceled leader err = %v, want ErrStampServiceUnavailable", err)
			}
		case <-time.After(1 * time.Second):
			t.Fatal("canceled leader did not return promptly before release")
		}

		close(release)
		wg.Wait()
		close(errs)
		for err := range errs {
			t.Fatal(err)
		}
		if got := calls.Load(); got != 1 {
			t.Fatalf("upstream image calls = %d, want 1", got)
		}
	})
}

func TestStampImageDiskCache(t *testing.T) {
	t.Parallel()

	const stampCLower = "a1b2c3d4-e5f6-4a7b-8c9d-0e1f2a3b4c5d"
	type traQStamp struct {
		ID     string `json:"id"`
		Name   string `json:"name"`
		FileID string `json:"fileId"`
	}

	type diskEnv struct {
		mu         sync.Mutex
		stampsList []traQStamp
		images     map[string][]byte
		imageCalls map[string]int
		clock      *fakeClock
		dir        string
		store      *handler.StampStore
	}

	newEnv := func(t *testing.T, l1Max int, l2Max int64, ttl time.Duration) *diskEnv {
		t.Helper()
		env := &diskEnv{
			stampsList: []traQStamp{
				{ID: stampALower, Name: "a", FileID: "file-a-1"},
				{ID: stampBLower, Name: "b", FileID: "file-b-1"},
				{ID: stampCLower, Name: "c", FileID: "file-c-1"},
			},
			images: map[string][]byte{
				stampALower: []byte("img-a-v1"), // 8 bytes
				stampBLower: []byte("img-b-v1"), // 8 bytes
				stampCLower: []byte("img-c-v1"), // 8 bytes
			},
			imageCalls: map[string]int{},
			clock:      newFakeClock(time.Date(2026, 12, 24, 2, 0, 0, 0, time.UTC)),
			dir:        t.TempDir(),
		}
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			env.mu.Lock()
			defer env.mu.Unlock()
			if r.URL.Path == "/api/v3/stamps" {
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(env.stampsList)
				return
			}
			for id, body := range env.images {
				if r.URL.Path == "/api/v3/stamps/"+id+"/image" {
					env.imageCalls[id]++
					w.Header().Set("Content-Type", "image/png")
					_, _ = w.Write(body)
					return
				}
			}
			http.Error(w, "not found", http.StatusNotFound)
		}))
		t.Cleanup(srv.Close)

		fetcher := handler.NewHTTPTraQStampFetcher(srv.URL+"/api/v3", "token", srv.Client())
		env.store = handler.NewStampStore(fetcher, handler.StampStoreConfig{
			TTL:                    10 * time.Minute,
			ImageCacheTTL:          ttl,
			ImageCacheMaxBytes:     l1Max,
			ImageDiskCacheDir:      env.dir,
			ImageDiskCacheMaxBytes: l2Max,
			Now:                    env.clock.Now,
		})
		return env
	}

	getCalls := func(env *diskEnv, id string) int {
		env.mu.Lock()
		defer env.mu.Unlock()
		return env.imageCalls[id]
	}

	countImgFiles := func(t *testing.T, dir string) int {
		t.Helper()
		entries, err := os.ReadDir(dir)
		if err != nil {
			t.Fatalf("ReadDir(%s): %v", dir, err)
		}
		count := 0
		for _, entry := range entries {
			if strings.HasSuffix(entry.Name(), ".img") {
				count++
			}
		}
		return count
	}

	t.Run("L1追い出し後もL2ディスクキャッシュからヒットしETagを保持する", func(t *testing.T) {
		t.Parallel()
		// L1 は 8 バイト（1 件）、L2 は 32 バイト（4 件）
		env := newEnv(t, 8, 32, 1*time.Hour)

		imgA1, err := env.store.FetchImage(context.Background(), stampALower)
		if err != nil || string(imgA1.Body) != "img-a-v1" || imgA1.ETag == "" {
			t.Fatalf("fetch A = (%q, etag=%q, err=%v)", imgA1.Body, imgA1.ETag, err)
		}
		// B を取得すると A は L1 から追い出されるが L2 に残る
		if _, err := env.store.FetchImage(context.Background(), stampBLower); err != nil {
			t.Fatalf("fetch B: %v", err)
		}
		imgA2, err := env.store.FetchImage(context.Background(), stampALower)
		if err != nil || string(imgA2.Body) != "img-a-v1" || imgA2.ETag != imgA1.ETag {
			t.Fatalf("fetch A from L2 = (%q, etag=%q, err=%v)", imgA2.Body, imgA2.ETag, err)
		}
		if got := getCalls(env, stampALower); got != 1 {
			t.Fatalf("upstream calls for A = %d, want 1 (served from L2)", got)
		}
	})

	t.Run("L2のLRU追い出しでファイルも削除される", func(t *testing.T) {
		t.Parallel()
		// L1 は 8 バイト、L2 は 16 バイト（2 件）
		env := newEnv(t, 8, 16, 1*time.Hour)

		if _, err := env.store.FetchImage(context.Background(), stampALower); err != nil {
			t.Fatalf("fetch A: %v", err)
		}
		if _, err := env.store.FetchImage(context.Background(), stampBLower); err != nil {
			t.Fatalf("fetch B: %v", err)
		}
		// A を再参照して L2 の最古を B にする
		if _, err := env.store.FetchImage(context.Background(), stampALower); err != nil {
			t.Fatalf("touch A: %v", err)
		}
		// C を入れると B が L2 から追い出される
		if _, err := env.store.FetchImage(context.Background(), stampCLower); err != nil {
			t.Fatalf("fetch C: %v", err)
		}
		if got := countImgFiles(t, env.dir); got != 2 {
			t.Fatalf("disk cache file count = %d, want 2", got)
		}
		// A は L2 に残っているため上流を叩かない
		if _, err := env.store.FetchImage(context.Background(), stampALower); err != nil {
			t.Fatalf("fetch A after C: %v", err)
		}
		if got := getCalls(env, stampALower); got != 1 {
			t.Fatalf("A upstream calls = %d, want 1", got)
		}
		// B は追い出されたため上流から再取得される
		if _, err := env.store.FetchImage(context.Background(), stampBLower); err != nil {
			t.Fatalf("fetch B after eviction: %v", err)
		}
		if got := getCalls(env, stampBLower); got != 2 {
			t.Fatalf("B upstream calls = %d, want 2", got)
		}
	})

	t.Run("一覧リフレッシュでのfileId変更と削除でL2も無効化される", func(t *testing.T) {
		t.Parallel()
		env := newEnv(t, 8, 64, 1*time.Hour)

		if _, err := env.store.List(context.Background()); err != nil {
			t.Fatalf("initial List: %v", err)
		}
		for _, id := range []string{stampALower, stampBLower, stampCLower} {
			if _, err := env.store.FetchImage(context.Background(), id); err != nil {
				t.Fatalf("warm %s: %v", id, err)
			}
		}
		if got := countImgFiles(t, env.dir); got != 3 {
			t.Fatalf("disk cache file count = %d, want 3", got)
		}

		// A は fileId 変更、B は維持、C は削除
		env.mu.Lock()
		env.stampsList = []traQStamp{
			{ID: stampALower, Name: "a", FileID: "file-a-2"},
			{ID: stampBLower, Name: "b", FileID: "file-b-1"},
		}
		env.images[stampALower] = []byte("img-a-v2")
		delete(env.images, stampCLower)
		env.mu.Unlock()

		env.clock.Advance(11 * time.Minute)
		if _, err := env.store.List(context.Background()); err != nil {
			t.Fatalf("refresh List: %v", err)
		}
		if got := countImgFiles(t, env.dir); got != 1 {
			t.Fatalf("disk cache file count after invalidate = %d, want 1", got)
		}

		imgA, err := env.store.FetchImage(context.Background(), stampALower)
		if err != nil || string(imgA.Body) != "img-a-v2" || getCalls(env, stampALower) != 2 {
			t.Fatalf("A after invalidate = (%q, %v), calls=%d", imgA.Body, err, getCalls(env, stampALower))
		}
		imgB, err := env.store.FetchImage(context.Background(), stampBLower)
		if err != nil || string(imgB.Body) != "img-b-v1" || getCalls(env, stampBLower) != 1 {
			t.Fatalf("B should stay cached in L2 = (%q, %v), calls=%d", imgB.Body, err, getCalls(env, stampBLower))
		}
		if _, err := env.store.FetchImage(context.Background(), stampCLower); !errors.Is(err, handler.ErrStampNotFound) {
			t.Fatalf("deleted C err = %v, want ErrStampNotFound", err)
		}
	})

	t.Run("L2のTTL経過後は再取得される", func(t *testing.T) {
		t.Parallel()
		env := newEnv(t, 8, 64, 1*time.Hour)

		if _, err := env.store.FetchImage(context.Background(), stampALower); err != nil {
			t.Fatalf("fetch A: %v", err)
		}
		if _, err := env.store.FetchImage(context.Background(), stampBLower); err != nil {
			t.Fatalf("fetch B: %v", err)
		}
		env.clock.Advance(1 * time.Hour)
		if _, err := env.store.FetchImage(context.Background(), stampALower); err != nil {
			t.Fatalf("fetch A after TTL: %v", err)
		}
		if got := getCalls(env, stampALower); got != 2 {
			t.Fatalf("A calls after TTL = %d, want 2", got)
		}
	})

	t.Run("ディスク上のファイルが外部から消されても上流にフォールバックする", func(t *testing.T) {
		t.Parallel()
		env := newEnv(t, 8, 64, 1*time.Hour)

		if _, err := env.store.FetchImage(context.Background(), stampALower); err != nil {
			t.Fatalf("fetch A: %v", err)
		}
		// B を入れて A を L1 から追い出す
		if _, err := env.store.FetchImage(context.Background(), stampBLower); err != nil {
			t.Fatalf("fetch B: %v", err)
		}
		// ディスクキャッシュのファイルをすべて消す
		entries, err := os.ReadDir(env.dir)
		if err != nil {
			t.Fatalf("ReadDir: %v", err)
		}
		for _, entry := range entries {
			_ = os.Remove(filepath.Join(env.dir, entry.Name()))
		}

		imgA, err := env.store.FetchImage(context.Background(), stampALower)
		if err != nil || string(imgA.Body) != "img-a-v1" {
			t.Fatalf("fallback fetch A = (%q, %v)", imgA.Body, err)
		}
		if got := getCalls(env, stampALower); got != 2 {
			t.Fatalf("A calls after missing file = %d, want 2", got)
		}
	})

	t.Run("起動時の残存ファイル掃除と書き込み不可パスでのL1フォールバック", func(t *testing.T) {
		t.Parallel()

		dir := t.TempDir()
		staleImg := filepath.Join(dir, "old.img")
		staleTmp := filepath.Join(dir, "tmp-leftover")
		unrelated := filepath.Join(dir, "keep.txt")
		for _, p := range []string{staleImg, staleTmp, unrelated} {
			if err := os.WriteFile(p, []byte("x"), 0o600); err != nil {
				t.Fatalf("write %s: %v", p, err)
			}
		}
		_ = handler.NewStampStore(handler.NewFakeStampFetcher(nil), handler.StampStoreConfig{
			ImageDiskCacheDir: dir,
		})
		if _, err := os.Stat(staleImg); !os.IsNotExist(err) {
			t.Fatalf("stale .img should be removed")
		}
		if _, err := os.Stat(staleTmp); !os.IsNotExist(err) {
			t.Fatalf("stale tmp-* should be removed")
		}
		if _, err := os.Stat(unrelated); err != nil {
			t.Fatalf("unrelated file should be preserved: %v", err)
		}

		// 通常ファイルをディレクトリとして指定しても起動・取得は L1 のみで成功する
		badStore := handler.NewStampStore(handler.NewFakeStampFetcher(nil), handler.StampStoreConfig{
			ImageDiskCacheDir: unrelated,
		})
		if badStore.DiskCacheEnabled() {
			t.Fatalf("DiskCacheEnabled() = true, want false")
		}
		img, err := badStore.FetchImage(context.Background(), stampALower)
		if err != nil || len(img.Body) == 0 {
			t.Fatalf("fallback to L1 failed: (len=%d, err=%v)", len(img.Body), err)
		}
	})

	t.Run("L2からL1へ昇格しても元のfetchedAtからのTTLを超過しない", func(t *testing.T) {
		t.Parallel()
		env := newEnv(t, 8, 32, 1*time.Hour)

		// T=0 で A を取得し、B で A を L1 から追い出す
		if _, err := env.store.FetchImage(context.Background(), stampALower); err != nil {
			t.Fatalf("fetch A: %v", err)
		}
		if _, err := env.store.FetchImage(context.Background(), stampBLower); err != nil {
			t.Fatalf("fetch B: %v", err)
		}
		// T=59m で L2 から A を読み出して L1 へ昇格させる
		env.clock.Advance(59 * time.Minute)
		if _, err := env.store.FetchImage(context.Background(), stampALower); err != nil {
			t.Fatalf("fetch A at 59m: %v", err)
		}
		if got := getCalls(env, stampALower); got != 1 {
			t.Fatalf("A calls at 59m = %d, want 1", got)
		}
		// さらに 2 分後（T=1h01m）には元の取得時刻から TTL 超過のため L1 でも失効して再取得される
		env.clock.Advance(2 * time.Minute)
		if _, err := env.store.FetchImage(context.Background(), stampALower); err != nil {
			t.Fatalf("fetch A at 61m: %v", err)
		}
		if got := getCalls(env, stampALower); got != 2 {
			t.Fatalf("A calls at 61m = %d, want 2", got)
		}
	})

	t.Run("L2上限超過画像は保存されず既存エントリとファイルも削除される", func(t *testing.T) {
		t.Parallel()
		env := newEnv(t, 8, 16, 1*time.Hour)

		if _, err := env.store.List(context.Background()); err != nil {
			t.Fatalf("initial List: %v", err)
		}
		if _, err := env.store.FetchImage(context.Background(), stampALower); err != nil {
			t.Fatalf("fetch A: %v", err)
		}
		if got := countImgFiles(t, env.dir); got != 1 {
			t.Fatalf("file count = %d, want 1", got)
		}

		// A を上限（16 バイト）超過の画像へ差し替えて TTL 経過後に再取得する
		env.mu.Lock()
		env.images[stampALower] = bytes.Repeat([]byte("Z"), 20)
		env.mu.Unlock()
		env.clock.Advance(1 * time.Hour)

		for range 2 {
			img, err := env.store.FetchImage(context.Background(), stampALower)
			if err != nil || len(img.Body) != 20 {
				t.Fatalf("oversized A = (len=%d, err=%v)", len(img.Body), err)
			}
		}
		if got := countImgFiles(t, env.dir); got != 0 {
			t.Fatalf("file count after oversized replacement = %d, want 0", got)
		}
		if got := getCalls(env, stampALower); got != 3 {
			t.Fatalf("oversized A should not be cached, calls = %d, want 3", got)
		}
	})

	t.Run("L2書き込み中の無効化レースで古い画像やファイルが残らない", func(t *testing.T) {
		t.Parallel()

		var (
			mu          sync.Mutex
			stampsList  = []traQStamp{{ID: stampALower, Name: "a", FileID: "file-a-1"}}
			imageBody   = []byte("img-a-v1")
			firstFetch  = true
			fetchCalled = make(chan struct{})
			releaseOld  = make(chan struct{})
		)
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/api/v3/stamps" {
				mu.Lock()
				list := slices.Clone(stampsList)
				mu.Unlock()
				w.Header().Set("Content-Type", "application/json")
				_ = json.NewEncoder(w).Encode(list)
				return
			}
			if r.URL.Path == "/api/v3/stamps/"+stampALower+"/image" {
				mu.Lock()
				isFirst := firstFetch
				firstFetch = false
				body := slices.Clone(imageBody)
				mu.Unlock()
				if isFirst {
					close(fetchCalled)
					<-releaseOld
				}
				w.Header().Set("Content-Type", "image/png")
				_, _ = w.Write(body)
				return
			}
			http.Error(w, "not found", http.StatusNotFound)
		}))
		defer srv.Close()

		dir := t.TempDir()
		clock := newFakeClock(time.Date(2026, 12, 24, 2, 0, 0, 0, time.UTC))
		fetcher := handler.NewHTTPTraQStampFetcher(srv.URL+"/api/v3", "token", srv.Client())
		store := handler.NewStampStore(fetcher, handler.StampStoreConfig{
			TTL:                    10 * time.Minute,
			ImageCacheTTL:          1 * time.Hour,
			ImageCacheMaxBytes:     8,
			ImageDiskCacheDir:      dir,
			ImageDiskCacheMaxBytes: 64,
			Now:                    clock.Now,
		})

		if _, err := store.List(context.Background()); err != nil {
			t.Fatalf("initial List: %v", err)
		}

		oldDone := make(chan struct{})
		go func() {
			defer close(oldDone)
			_, _ = store.FetchImage(context.Background(), stampALower)
		}()
		<-fetchCalled

		mu.Lock()
		stampsList = []traQStamp{{ID: stampALower, Name: "a", FileID: "file-a-2"}}
		imageBody = []byte("img-a-v2")
		mu.Unlock()

		clock.Advance(11 * time.Minute)
		if _, err := store.List(context.Background()); err != nil {
			t.Fatalf("refresh List: %v", err)
		}

		close(releaseOld)
		<-oldDone

		if got := countImgFiles(t, dir); got != 0 {
			t.Fatalf("stale disk file should not remain after in-flight invalidation, count = %d", got)
		}
		imgNew, err := store.FetchImage(context.Background(), stampALower)
		if err != nil || string(imgNew.Body) != "img-a-v2" {
			t.Fatalf("after in-flight invalidation = (%q, %v), want img-a-v2", imgNew.Body, err)
		}
	})

	t.Run("L2のみの画像でもIf-None-Match一致ならディスク読込なしで304を返す", func(t *testing.T) {
		t.Parallel()
		env := newEnv(t, 8, 64, 1*time.Hour)
		e := testRouterWithStamps(nil, env.store)

		// A を取得し、B を取得して A を L1 から追い出す（A は L2 のみに存在）
		reqA := httptest.NewRequest(http.MethodGet, "/api/stamps/"+stampALower+"/image", nil)
		reqA.Header.Set(handler.HeaderForwardedUser, alice)
		resA := httptest.NewRecorder()
		e.ServeHTTP(resA, reqA)
		if resA.Code != http.StatusOK {
			t.Fatalf("initial GET A = %d", resA.Code)
		}
		etagA := resA.Header().Get("ETag")

		reqB := httptest.NewRequest(http.MethodGet, "/api/stamps/"+stampBLower+"/image", nil)
		reqB.Header.Set(handler.HeaderForwardedUser, alice)
		resB := httptest.NewRecorder()
		e.ServeHTTP(resB, reqB)
		if resB.Code != http.StatusOK {
			t.Fatalf("GET B = %d, want 200", resB.Code)
		}

		// L2 の実ファイルを消しても、ETag インデックスからディスク読込なしで 304 が返る
		entries, err := os.ReadDir(env.dir)
		if err != nil {
			t.Fatalf("ReadDir: %v", err)
		}
		for _, entry := range entries {
			_ = os.Remove(filepath.Join(env.dir, entry.Name()))
		}

		req304 := httptest.NewRequest(http.MethodGet, "/api/stamps/"+stampALower+"/image", nil)
		req304.Header.Set(handler.HeaderForwardedUser, alice)
		req304.Header.Set("If-None-Match", "W/"+etagA)
		res304 := httptest.NewRecorder()
		e.ServeHTTP(res304, req304)
		if res304.Code != http.StatusNotModified || res304.Body.Len() != 0 {
			t.Fatalf("L2 304 response = (%d, len=%d), want (304, 0)", res304.Code, res304.Body.Len())
		}
		if got := getCalls(env, stampALower); got != 1 {
			t.Fatalf("A upstream calls = %d, want 1", got)
		}
	})
}
