package handler_test

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"net/http"
	"net/http/httptest"
	"net/url"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"
	"unicode/utf8"

	"github.com/jmoiron/sqlx"
	"github.com/labstack/echo/v4"

	"github.com/traP-jp/h26w_21/server/handler"
)

type stubEmbedder struct {
	mu    sync.Mutex
	calls []string
	fn    func(text string) ([]float32, error)
}

func (s *stubEmbedder) EmbedText(_ context.Context, text string) ([]float32, error) {
	s.mu.Lock()
	s.calls = append(s.calls, text)
	fn := s.fn
	s.mu.Unlock()
	return fn(text)
}

func (s *stubEmbedder) callCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()
	return len(s.calls)
}

func testRouterWithVectorIndex(db *sqlx.DB, index *handler.VectorIndex) *echo.Echo {
	e := echo.New()
	h := handler.NewWithVectorIndex(db, index)
	e.Use(h.RequireMember)
	h.RegisterRoutes(e)
	return e
}

func TestHTTPEmbedder(t *testing.T) {
	t.Parallel()

	t.Run("calls POST /v1/embeddings/text with bearer auth and truncates to 8192 runes", func(t *testing.T) {
		var gotMethod, gotPath, gotAuth, gotContentType string
		var gotText string
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			gotMethod = r.Method
			gotPath = r.URL.Path
			gotAuth = r.Header.Get("Authorization")
			gotContentType = r.Header.Get("Content-Type")
			var req struct {
				Text string `json:"text"`
			}
			if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
				t.Errorf("decode request: %v", err)
			}
			gotText = req.Text
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"vector":[3,4]}`))
		}))
		t.Cleanup(srv.Close)

		embedder := handler.NewHTTPEmbedder(srv.URL, "secret-token", srv.Client())
		longInput := strings.Repeat("あ", 9000)
		vec, err := embedder.EmbedText(context.Background(), longInput)
		if err != nil {
			t.Fatalf("EmbedText error: %v", err)
		}
		if gotMethod != http.MethodPost {
			t.Fatalf("method = %q, want POST", gotMethod)
		}
		if gotPath != "/v1/embeddings/text" {
			t.Fatalf("path = %q, want /v1/embeddings/text", gotPath)
		}
		if gotAuth != "Bearer secret-token" {
			t.Fatalf("Authorization = %q, want Bearer secret-token", gotAuth)
		}
		if gotContentType != "application/json" {
			t.Fatalf("Content-Type = %q, want application/json", gotContentType)
		}
		if utf8.RuneCountInString(gotText) != 8192 {
			t.Fatalf("sent rune count = %d, want 8192", utf8.RuneCountInString(gotText))
		}
		if len(vec) != 2 || math.Abs(float64(vec[0])-0.6) > 1e-5 || math.Abs(float64(vec[1])-0.8) > 1e-5 {
			t.Fatalf("normalized vector = %v, want [0.6 0.8]", vec)
		}
	})

	t.Run("handles 503, 429, 400, invalid JSON, zero vector, and truncates huge error body", func(t *testing.T) {
		for _, tc := range []struct {
			name   string
			status int
			header string
			body   string
		}{
			{name: "503 with Retry-After", status: http.StatusServiceUnavailable, header: "5", body: `{"message":"busy"}`},
			{name: "429 with Retry-After", status: http.StatusTooManyRequests, header: "3", body: `{"message":"rate limited"}`},
			{name: "400 bad request", status: http.StatusBadRequest, body: strings.Repeat("x", 2000)},
			{name: "invalid JSON", status: http.StatusOK, body: `{not-json`},
			{name: "zero vector", status: http.StatusOK, body: `{"vector":[0,0,0]}`},
		} {
			t.Run(tc.name, func(t *testing.T) {
				srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if tc.header != "" {
						w.Header().Set("Retry-After", tc.header)
					}
					w.WriteHeader(tc.status)
					_, _ = w.Write([]byte(tc.body))
				}))
				t.Cleanup(srv.Close)

				embedder := handler.NewHTTPEmbedder(srv.URL, "", srv.Client())
				_, err := embedder.EmbedText(context.Background(), "hello")
				if err == nil {
					t.Fatalf("%s: expected error", tc.name)
				}
				if tc.status == http.StatusBadRequest && len(err.Error()) > 600 {
					t.Fatalf("error body was not truncated: len=%d", len(err.Error()))
				}
			})
		}
	})
}

func TestVectorIndexQueryCacheAndSingleflight(t *testing.T) {
	t.Parallel()

	t.Run("deduplicates concurrent identical queries", func(t *testing.T) {
		var calls atomic.Int32
		started := make(chan struct{})
		release := make(chan struct{})
		embedder := &stubEmbedder{
			fn: func(string) ([]float32, error) {
				if calls.Add(1) == 1 {
					close(started)
					<-release
				}
				return []float32{1, 0}, nil
			},
		}
		index := handler.NewVectorIndex(nil, embedder, handler.VectorIndexConfig{
			MinScore:       0.2,
			QueryCacheSize: 2,
		})

		const goroutines = 5
		var wg sync.WaitGroup
		wg.Add(goroutines)
		errs := make(chan error, goroutines)
		for range goroutines {
			go func() {
				defer wg.Done()
				vec, err := index.EmbedQuery(context.Background(), "same-query")
				if err != nil {
					errs <- err
					return
				}
				if len(vec) != 2 {
					errs <- fmt.Errorf("unexpected vector len %d", len(vec))
				}
			}()
		}
		<-started
		// 他の goroutine が singleflight に合流する時間を少し待つ
		time.Sleep(15 * time.Millisecond)
		close(release)
		wg.Wait()
		close(errs)
		for err := range errs {
			t.Fatal(err)
		}
		if got := calls.Load(); got != 1 {
			t.Fatalf("concurrent identical queries invoked embedder %d times, want 1", got)
		}
	})

	t.Run("evicts oldest query when cache exceeds capacity", func(t *testing.T) {
		embedder := &stubEmbedder{
			fn: func(string) ([]float32, error) {
				return []float32{1, 0}, nil
			},
		}
		index := handler.NewVectorIndex(nil, embedder, handler.VectorIndexConfig{
			MinScore:       0.2,
			QueryCacheSize: 2,
		})

		for _, q := range []string{"q1", "q2", "q3"} {
			if _, err := index.EmbedQuery(context.Background(), q); err != nil {
				t.Fatalf("EmbedQuery(%q): %v", q, err)
			}
		}
		// q2 と q3 はキャッシュに残っている
		if _, err := index.EmbedQuery(context.Background(), "q2"); err != nil {
			t.Fatal(err)
		}
		if _, err := index.EmbedQuery(context.Background(), "q3"); err != nil {
			t.Fatal(err)
		}
		if embedder.callCount() != 3 {
			t.Fatalf("callCount = %d, want 3", embedder.callCount())
		}
		// q1 は追い出されているので再呼び出しされる
		if _, err := index.EmbedQuery(context.Background(), "q1"); err != nil {
			t.Fatal(err)
		}
		if embedder.callCount() != 4 {
			t.Fatalf("callCount after evicted key = %d, want 4", embedder.callCount())
		}
	})
}

func TestVectorSearchValidation(t *testing.T) {
	t.Parallel()
	e := testRouter(nil)

	for _, query := range []string{
		"vectorQuery=",
		"vectorQuery=%20%E3%80%80",
		"vectorQuery=" + strings.Repeat("a", 501),
		"vectorQuery=a&vectorQuery=b",
		"fullText=go&vectorQuery=go",
		"sort=relevance",
		"vectorQuery=go&sort=unknown",
	} {
		apiRequest(t, e, http.MethodGet, "/api/questions?"+query, alice, "", http.StatusBadRequest)
	}

	// 認証なしは 401
	apiRequest(t, e, http.MethodGet, "/api/questions?vectorQuery=go", "", "", http.StatusUnauthorized)

	// Embedder 未設定時は 503
	apiRequest(t, e, http.MethodGet, "/api/questions?vectorQuery=go", alice, "", http.StatusServiceUnavailable)
}

func TestVectorSearchWithMySQL(t *testing.T) {
	t.Run("relevance ordering, answer create and edit, minScore threshold, and DB reload", func(t *testing.T) {
		db, _ := startTestDatabase(t)
		embedder := &stubEmbedder{
			fn: func(text string) ([]float32, error) {
				switch {
				case strings.Contains(text, "docker-strong"):
					return []float32{1, 0, 0}, nil
				case strings.Contains(text, "docker-medium"):
					return []float32{0.6, 0.8, 0}, nil
				case strings.Contains(text, "music-only"):
					return []float32{0, 0, 1}, nil
				case strings.Contains(text, "docker-updated"):
					return []float32{0.95, 0.31225, 0}, nil
				default:
					return []float32{0, 1, 0}, nil
				}
			},
		}
		index := handler.NewVectorIndex(db, embedder, handler.VectorIndexConfig{
			MinScore:        0.2,
			RequestInterval: -1,
		})
		e := testRouterWithVectorIndex(db, index)

		// q1: 質問本体が docker-medium (score 0.6)
		q1 := postQuestion(t, e, alice, `{"title":"コンテナ設定","body":"docker-medium の相談","category":"programming"}`)
		// q2: 質問本体は無関係だが回答が docker-strong (score 1.0)
		q2 := postQuestion(t, e, bob, `{"title":"開発環境","body":"music-only の質問","category":"programming"}`)
		ans := decodeResponse[handler.Answer](t, apiRequest(t, e, http.MethodPost, fmt.Sprintf("/api/questions/%d/answers", q2.ID), carol, `{"body":"回答に docker-strong があります"}`, http.StatusCreated))
		// q3: 類似度 0.0（閾値未満で除外される）
		q3 := postQuestion(t, e, carol, `{"title":"作曲について","body":"music-only の相談","category":"creation"}`)

		updated, err := index.SyncOnce(context.Background())
		if err != nil {
			t.Fatalf("SyncOnce: %v", err)
		}
		if updated != 4 {
			t.Fatalf("SyncOnce updated = %d, want 4 (3 questions + 1 answer)", updated)
		}

		// 変更がなければ 2 回目の SyncOnce では Embedding API を呼ばない
		callsBefore := embedder.callCount()
		updated, err = index.SyncOnce(context.Background())
		if err != nil {
			t.Fatalf("second SyncOnce: %v", err)
		}
		if updated != 0 || embedder.callCount() != callsBefore {
			t.Fatalf("second SyncOnce updated=%d calls=%d->%d, want no-op", updated, callsBefore, embedder.callCount())
		}

		// カテゴリやタグだけ変更しても本文ハッシュは変わらないため Embedding API を呼ばない
		apiRequest(t, e, http.MethodPatch, fmt.Sprintf("/api/questions/%d", q1.ID), alice, `{"category":"relationship"}`, http.StatusOK)
		apiRequest(t, e, http.MethodPut, fmt.Sprintf("/api/questions/%d/tags", q1.ID), bob, `{"tags":["Docker"]}`, http.StatusOK)
		callsBefore = embedder.callCount()
		updated, err = index.SyncOnce(context.Background())
		if err != nil {
			t.Fatalf("SyncOnce after category/tag edit: %v", err)
		}
		if updated != 0 || embedder.callCount() != callsBefore {
			t.Fatalf("category/tag edit should not re-embed: updated=%d calls=%d->%d", updated, callsBefore, embedder.callCount())
		}

		// sort 省略で自動的に relevance 順: q2(1.0) -> q1(0.6), q3(0.0) は閾値未満で除外
		// unansweredCount は全体の未回答件数（q1 と q3 の 2 件）
		got := listQuestionIDs(t, e, "/api/questions?vectorQuery="+url.QueryEscape("docker-strong"))
		if !slices.Equal(got.ids, []int32{q2.ID, q1.ID}) || got.total != 2 || got.unansweredCount != 2 {
			t.Fatalf("vectorQuery=docker-strong = %+v, want ids=[%d %d] total=2 unansweredCount=2", got, q2.ID, q1.ID)
		}

		// q2 の回答本文を music-only に編集すると再ベクトル化され、q2 はヒットしなくなる
		apiRequest(t, e, http.MethodPatch, fmt.Sprintf("/api/answers/%d", ans.ID), carol, `{"body":"music-only に編集しました"}`, http.StatusOK)
		updated, err = index.SyncOnce(context.Background())
		if err != nil {
			t.Fatalf("SyncOnce after answer edit: %v", err)
		}
		if updated != 1 {
			t.Fatalf("SyncOnce after answer edit = %d, want 1", updated)
		}
		gotAfterAnsEdit := listQuestionIDs(t, e, "/api/questions?vectorQuery="+url.QueryEscape("docker-strong"))
		if !slices.Equal(gotAfterAnsEdit.ids, []int32{q1.ID}) || gotAfterAnsEdit.total != 1 {
			t.Fatalf("after answer edit = %+v, want [%d]", gotAfterAnsEdit, q1.ID)
		}

		// q3 の本文を更新すると再ベクトル化され、検索結果に入る
		apiRequest(t, e, http.MethodPatch, fmt.Sprintf("/api/questions/%d", q3.ID), carol, `{"body":"docker-updated に更新しました"}`, http.StatusOK)
		updated, err = index.SyncOnce(context.Background())
		if err != nil {
			t.Fatalf("SyncOnce after question update: %v", err)
		}
		if updated != 1 {
			t.Fatalf("SyncOnce after question update = %d, want 1", updated)
		}

		// 新しい VectorIndex で DB の float16 BLOB から復元しても同じ結果になる
		reloaded := handler.NewVectorIndex(db, embedder, handler.VectorIndexConfig{
			MinScore:        0.2,
			RequestInterval: -1,
		})
		if err := reloaded.LoadFromDB(context.Background()); err != nil {
			t.Fatalf("LoadFromDB: %v", err)
		}
		eReloaded := testRouterWithVectorIndex(db, reloaded)
		gotAfter := listQuestionIDs(t, eReloaded, "/api/questions?vectorQuery="+url.QueryEscape("docker-strong"))
		if !slices.Equal(gotAfter.ids, []int32{q3.ID, q1.ID}) || gotAfter.total != 2 {
			t.Fatalf("reloaded vectorQuery = %+v, want ids=[%d %d] total=2", gotAfter, q3.ID, q1.ID)
		}

		// プロバイダ切替（FakeEmbedder へ変更）時は embedder_id 不一致により自動で全件再生成される
		fakeIndex := handler.NewVectorIndex(db, handler.NewFakeEmbedder(0), handler.VectorIndexConfig{
			MinScore:        0.2,
			RequestInterval: -1,
		})
		reindexed, err := fakeIndex.SyncOnce(context.Background())
		if err != nil {
			t.Fatalf("SyncOnce after provider switch: %v", err)
		}
		if reindexed != 4 {
			t.Fatalf("reindexed after provider switch = %d, want 4", reindexed)
		}

		// 500 文字境界（有効）
		maxQuery := strings.Repeat("a", 500)
		apiRequest(t, eReloaded, http.MethodGet, "/api/questions?vectorQuery="+maxQuery, alice, "", http.StatusOK)
	})

	t.Run("filters, all sort orders, tie breakers, pagination, and query cache", func(t *testing.T) {
		db, _ := startTestDatabase(t)
		embedder := &stubEmbedder{
			fn: func(text string) ([]float32, error) {
				if strings.Contains(text, "tie") {
					return []float32{0.8, 0.6, 0}, nil
				}
				return []float32{1, 0, 0}, nil
			},
		}
		index := handler.NewVectorIndex(db, embedder, handler.VectorIndexConfig{
			MinScore:        0.2,
			RequestInterval: -1,
		})
		e := testRouterWithVectorIndex(db, index)

		// q1, q2 は同スコア (0.8)、q3 は高スコア (1.0)
		q1 := postQuestion(t, e, alice, `{"title":"q1","body":"tie topic","category":"programming","tags":["Go","Docker"]}`)
		q2 := postQuestion(t, e, alice, `{"title":"q2","body":"tie topic","category":"programming","tags":["Go"]}`)
		q3 := postQuestion(t, e, bob, `{"title":"q3","body":"top topic","category":"relationship","tags":["Vue"]}`)

		// q1 に回答 2 件・気になる 1 件を付与し、q2 をクローズする
		apiRequest(t, e, http.MethodPost, fmt.Sprintf("/api/questions/%d/answers", q1.ID), bob, `{"body":"tie answer 1"}`, http.StatusCreated)
		apiRequest(t, e, http.MethodPost, fmt.Sprintf("/api/questions/%d/answers", q1.ID), carol, `{"body":"tie answer 2"}`, http.StatusCreated)
		apiRequest(t, e, http.MethodPost, fmt.Sprintf("/api/questions/%d/interest", q1.ID), bob, "", http.StatusOK)
		apiRequest(t, e, http.MethodPost, fmt.Sprintf("/api/questions/%d/close", q2.ID), alice, "", http.StatusOK)

		if _, err := index.SyncOnce(context.Background()); err != nil {
			t.Fatalf("SyncOnce: %v", err)
		}

		// relevance 順 + 同点タイブレーク（createdAt DESC, id DESC）: q3(1.0) -> q2(0.8, newer) -> q1(0.8, older)
		rel := listQuestionIDs(t, e, "/api/questions?vectorQuery=top&sort=relevance")
		if !slices.Equal(rel.ids, []int32{q3.ID, q2.ID, q1.ID}) || rel.total != 3 {
			t.Fatalf("relevance order = %+v, want [%d %d %d]", rel, q3.ID, q2.ID, q1.ID)
		}

		// ページネーション + 前後空白付き同一クエリのキャッシュ確認（EmbedText 呼び出しが増えない）
		callsBefore := embedder.callCount()
		page1 := listQuestionIDs(t, e, "/api/questions?vectorQuery="+url.QueryEscape("  top  ")+"&page=1&pageSize=2")
		page2 := listQuestionIDs(t, e, "/api/questions?vectorQuery=top&page=2&pageSize=2")
		page3 := listQuestionIDs(t, e, "/api/questions?vectorQuery=top&page=3&pageSize=2")
		if !slices.Equal(page1.ids, []int32{q3.ID, q2.ID}) || page1.total != 3 {
			t.Fatalf("page1 = %+v", page1)
		}
		if !slices.Equal(page2.ids, []int32{q1.ID}) || page2.total != 3 {
			t.Fatalf("page2 = %+v", page2)
		}
		if len(page3.ids) != 0 || page3.total != 3 {
			t.Fatalf("page3 = %+v", page3)
		}
		if embedder.callCount() != callsBefore {
			t.Fatalf("query cache missed: embedder calls %d -> %d", callsBefore, embedder.callCount())
		}

		// フィルタ併用（category, author, tag, status, unanswered）
		filtered := listQuestionIDs(t, e, "/api/questions?vectorQuery=top&category=programming&author="+alice+"&tag=Go")
		if !slices.Equal(filtered.ids, []int32{q2.ID, q1.ID}) || filtered.total != 2 {
			t.Fatalf("filtered = %+v", filtered)
		}
		multiTagFiltered := listQuestionIDs(t, e, "/api/questions?vectorQuery=top&tag=Go&tag=Docker")
		if !slices.Equal(multiTagFiltered.ids, []int32{q1.ID}) || multiTagFiltered.total != 1 {
			t.Fatalf("multiTagFiltered = %+v", multiTagFiltered)
		}
		closedOnly := listQuestionIDs(t, e, "/api/questions?vectorQuery=top&status=closed")
		if !slices.Equal(closedOnly.ids, []int32{q2.ID}) {
			t.Fatalf("status=closed = %+v, want [%d]", closedOnly, q2.ID)
		}
		unansweredOpen := listQuestionIDs(t, e, "/api/questions?vectorQuery=top&status=open&unanswered=true")
		if !slices.Equal(unansweredOpen.ids, []int32{q3.ID}) {
			t.Fatalf("status=open&unanswered=true = %+v, want [%d]", unansweredOpen, q3.ID)
		}

		// 他の全 sort 順（newest, updated, answers, interest）との併用
		byNewest := listQuestionIDs(t, e, "/api/questions?vectorQuery=top&sort=newest")
		if !slices.Equal(byNewest.ids, []int32{q3.ID, q2.ID, q1.ID}) {
			t.Fatalf("sort=newest = %+v, want [%d %d %d]", byNewest, q3.ID, q2.ID, q1.ID)
		}
		byUpdated := listQuestionIDs(t, e, "/api/questions?vectorQuery=top&sort=updated")
		if !slices.Equal(byUpdated.ids, []int32{q1.ID, q3.ID, q2.ID}) {
			t.Fatalf("sort=updated = %+v, want [%d %d %d]", byUpdated, q1.ID, q3.ID, q2.ID)
		}
		byAnswers := listQuestionIDs(t, e, "/api/questions?vectorQuery=top&sort=answers")
		if !slices.Equal(byAnswers.ids, []int32{q1.ID, q3.ID, q2.ID}) {
			t.Fatalf("sort=answers = %+v, want [%d %d %d]", byAnswers, q1.ID, q3.ID, q2.ID)
		}
		byInterest := listQuestionIDs(t, e, "/api/questions?vectorQuery=top&sort=interest")
		if !slices.Equal(byInterest.ids, []int32{q1.ID, q3.ID, q2.ID}) {
			t.Fatalf("sort=interest = %+v, want [%d %d %d]", byInterest, q1.ID, q3.ID, q2.ID)
		}

		// vectorQuery でも body と stamps が返る（relevance / 非 relevance 両経路）
		apiRequest(t, e, http.MethodPost, fmt.Sprintf("/api/questions/%d/stamps/%s", q3.ID, stampALower), alice, "", http.StatusOK)
		for _, path := range []string{"/api/questions?vectorQuery=top&sort=relevance", "/api/questions?vectorQuery=top&sort=newest"} {
			page := decodeResponse[handler.QuestionPage](t, apiRequest(t, e, http.MethodGet, path, alice, "", http.StatusOK))
			if len(page.Items) != 3 || page.Items[0].ID != q3.ID || page.Items[0].Body != q3.Body ||
				len(page.Items[0].Stamps) != 1 || page.Items[0].Stamps[0].StampID != stampALower || !page.Items[0].Stamps[0].Stamped ||
				page.Items[1].Stamps == nil || len(page.Items[1].Stamps) != 0 {
				t.Fatalf("%s items = %+v", path, page.Items)
			}
		}
	})

	t.Run("background worker syncs on notify and skips non-retryable poison pill", func(t *testing.T) {
		db, _ := startTestDatabase(t)
		srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			var req struct {
				Text string `json:"text"`
			}
			_ = json.NewDecoder(r.Body).Decode(&req)
			if strings.Contains(req.Text, "poison-400") {
				http.Error(w, `{"message":"bad input"}`, http.StatusBadRequest)
				return
			}
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"vector":[1,0]}`))
		}))
		t.Cleanup(srv.Close)

		embedder := handler.NewHTTPEmbedder(srv.URL, "", srv.Client())
		index := handler.NewVectorIndex(db, embedder, handler.VectorIndexConfig{
			MinScore:        0.2,
			RequestInterval: -1,
			PollInterval:    time.Hour,
			InitialBackoff:  10 * time.Millisecond,
		})
		e := testRouterWithVectorIndex(db, index)

		ctx, cancel := context.WithCancel(context.Background())
		done := index.Start(ctx)
		t.Cleanup(func() {
			cancel()
			<-done
		})

		// q1 は 400 で非リトライ失敗するが、後続の q2 は止まらずベクトル化される
		postQuestion(t, e, alice, `{"title":"q1","body":"poison-400 text","category":"programming"}`)
		q2 := postQuestion(t, e, bob, `{"title":"q2","body":"healthy text","category":"programming"}`)

		deadline := time.Now().Add(3 * time.Second)
		for time.Now().Before(deadline) {
			got := listQuestionIDs(t, e, "/api/questions?vectorQuery=healthy")
			if slices.Equal(got.ids, []int32{q2.ID}) {
				return
			}
			time.Sleep(20 * time.Millisecond)
		}
		t.Fatalf("background worker did not index healthy question %d after poison pill", q2.ID)
	})

	t.Run("embedder outage returns 503 on search without breaking writes", func(t *testing.T) {
		db, _ := startTestDatabase(t)
		embedder := &stubEmbedder{
			fn: func(string) ([]float32, error) {
				return nil, errors.New("upstream 503")
			},
		}
		index := handler.NewVectorIndex(db, embedder, handler.VectorIndexConfig{MinScore: 0.2})
		e := testRouterWithVectorIndex(db, index)

		// 書き込みは Embedding API が落ちていても成功する
		q := postQuestion(t, e, alice, `{"title":"障害時の投稿","body":"正常に保存される","category":"programming"}`)
		apiRequest(t, e, http.MethodPost, fmt.Sprintf("/api/questions/%d/answers", q.ID), bob, `{"body":"回答も保存される"}`, http.StatusCreated)

		// ベクトル検索は 503 を返す
		apiRequest(t, e, http.MethodGet, "/api/questions?vectorQuery=test", alice, "", http.StatusServiceUnavailable)
		// 既存の fullText 検索は影響を受けない
		got := listQuestionIDs(t, e, "/api/questions?fullText="+url.QueryEscape("障害時"))
		if !slices.Equal(got.ids, []int32{q.ID}) {
			t.Fatalf("fullText during embedder outage = %+v", got)
		}
	})

	t.Run("whitespace-only answers are skipped and existing embeddings are deleted on edit", func(t *testing.T) {
		db, _ := startTestDatabase(t)
		embedder := &stubEmbedder{
			fn: func(text string) ([]float32, error) {
				if strings.TrimSpace(text) == "" {
					t.Errorf("EmbedText must not be called with empty text")
					return nil, errors.New("unexpected empty text")
				}
				if strings.Contains(text, "go-answer") {
					return []float32{0, 1}, nil
				}
				return []float32{1, 0}, nil
			},
		}
		index := handler.NewVectorIndex(db, embedder, handler.VectorIndexConfig{
			MinScore:        0.5,
			RequestInterval: -1,
		})
		e := testRouterWithVectorIndex(db, index)

		// 本文が空白のみの質問はタイトルでベクトル化される
		q := postQuestion(t, e, alice, `{"title":"タイトルのみ","body":"   ","category":"programming"}`)
		answersPath := fmt.Sprintf("/api/questions/%d/answers", q.ID)
		wsAnswer := decodeResponse[handler.Answer](t, apiRequest(t, e, http.MethodPost, answersPath, bob, `{"body":" \t\n"}`, http.StatusCreated))
		normalAnswer := decodeResponse[handler.Answer](t, apiRequest(t, e, http.MethodPost, answersPath, bob, `{"body":"go-answer"}`, http.StatusCreated))

		if _, err := index.SyncOnce(context.Background()); err != nil {
			t.Fatalf("SyncOnce initial: %v", err)
		}
		if embedder.callCount() != 2 {
			t.Fatalf("embedder calls = %d, want 2 (question + normal answer only)", embedder.callCount())
		}
		var count int
		if err := db.Get(&count, `SELECT COUNT(*) FROM qa_answer_embeddings WHERE answer_id = ?`, wsAnswer.ID); err != nil {
			t.Fatal(err)
		}
		if count != 0 {
			t.Fatalf("whitespace answer embedding rows = %d, want 0", count)
		}

		got := listQuestionIDs(t, e, "/api/questions?vectorQuery=go-answer")
		if !slices.Equal(got.ids, []int32{q.ID}) {
			t.Fatalf("vectorQuery=go-answer before edit = %+v, want [%d]", got, q.ID)
		}

		// 通常回答を空白のみに編集すると DB・キャッシュ双方の埋め込みが削除される
		answerPath := fmt.Sprintf("/api/answers/%d", normalAnswer.ID)
		apiRequest(t, e, http.MethodPatch, answerPath, bob, `{"body":" \u3000"}`, http.StatusOK)
		callsBeforeBlankEdit := embedder.callCount()
		if _, err := index.SyncOnce(context.Background()); err != nil {
			t.Fatalf("SyncOnce after blank edit: %v", err)
		}
		if embedder.callCount() != callsBeforeBlankEdit {
			t.Fatalf("embedder calls increased on blank edit: got %d, want %d", embedder.callCount(), callsBeforeBlankEdit)
		}
		if err := db.Get(&count, `SELECT COUNT(*) FROM qa_answer_embeddings WHERE answer_id = ?`, normalAnswer.ID); err != nil {
			t.Fatal(err)
		}
		if count != 0 {
			t.Fatalf("deleted answer embedding rows = %d, want 0", count)
		}

		got = listQuestionIDs(t, e, "/api/questions?vectorQuery=go-answer")
		if len(got.ids) != 0 {
			t.Fatalf("vectorQuery=go-answer after blank edit = %+v, want empty", got)
		}

		// 再度 SyncOnce しても Embedder は呼ばれず、通常テキストに戻せば再びヒットする
		if _, err := index.SyncOnce(context.Background()); err != nil {
			t.Fatalf("SyncOnce repeat: %v", err)
		}
		if embedder.callCount() != callsBeforeBlankEdit {
			t.Fatalf("embedder calls increased on repeated sync: got %d, want %d", embedder.callCount(), callsBeforeBlankEdit)
		}

		apiRequest(t, e, http.MethodPatch, answerPath, bob, `{"body":"go-answer again"}`, http.StatusOK)
		if _, err := index.SyncOnce(context.Background()); err != nil {
			t.Fatalf("SyncOnce after restore: %v", err)
		}
		got = listQuestionIDs(t, e, "/api/questions?vectorQuery=go-answer")
		if !slices.Equal(got.ids, []int32{q.ID}) {
			t.Fatalf("vectorQuery=go-answer after restore = %+v, want [%d]", got, q.ID)
		}
	})
}
