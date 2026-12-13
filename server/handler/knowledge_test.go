package handler_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/jmoiron/sqlx"
	"github.com/labstack/echo/v4"

	"github.com/traP-jp/h26w_21/server/handler"
	"github.com/traP-jp/h26w_21/server/schema"
	"github.com/traP-jp/h26w_21/server/testutil"
)

const (
	alice = "mock-alice"
	bob   = "mock-bob"
	admin = "mock-admin"
)

func TestKnowledgeAPIWithMySQL(t *testing.T) {
	t.Parallel()
	dsn := testutil.StartMySQL(t, context.Background())
	db := testutil.ConnectDB(t, dsn)
	t.Cleanup(func() { _ = db.Close() })
	if err := schema.Apply(dsn); err != nil {
		t.Fatal(err)
	}

	e := knowledgeTestRouter(t, db)
	for _, id := range []string{"", "not a traQ ID", strings.Repeat("a", 33)} {
		knowledgeRequest(t, e, http.MethodGet, "/api/questions", id, "", http.StatusUnauthorized)
	}
	profile := decodeKnowledge[handler.MemberProfile](t, knowledgeRequest(t, e, http.MethodGet, "/api/me", alice, "", http.StatusOK))
	if profile.TraqID != alice || profile.DisplayName != alice {
		t.Fatalf("initial profile = %+v", profile)
	}
	empty := decodeKnowledge[handler.QuestionPage](t, knowledgeRequest(t, e, http.MethodGet, "/api/questions", alice, "", http.StatusOK))
	if empty.Page != 1 || empty.PageSize != 20 || empty.TotalCount != 0 || empty.Items == nil || len(empty.Items) != 0 {
		t.Fatalf("initial page = %+v", empty)
	}

	knowledgeRequest(t, e, http.MethodPost, "/api/questions", alice, `{"title":"\u3000","body":"text"}`, http.StatusBadRequest)
	knowledgeRequest(t, e, http.MethodGet, "/api/questions?page=0", alice, "", http.StatusBadRequest)
	knowledgeRequest(t, e, http.MethodGet, "/api/questions?pageSize=101", alice, "", http.StatusBadRequest)
	knowledgeRequest(t, e, http.MethodGet, "/api/questions?page=abc", alice, "", http.StatusBadRequest)
	knowledgeRequest(t, e, http.MethodPost, "/api/questions", alice, `{"title":"質問"}`, http.StatusBadRequest)
	knowledgeRequest(t, e, http.MethodPost, "/api/questions", alice, `{"title":"質問","body":"text","extra":1}`, http.StatusBadRequest)
	knowledgeRequest(t, e, http.MethodPost, "/api/questions", alice, `{"title":"`+strings.Repeat("あ", 121)+`","body":"text"}`, http.StatusBadRequest)
	knowledgeRequest(t, e, http.MethodPatch, "/api/me", alice, `{"displayName":" \t"}`, http.StatusBadRequest)
	question := decodeKnowledge[handler.Question](t, knowledgeRequest(t, e, http.MethodPost, "/api/questions", alice, `{"title":"質問","body":"# Markdown\n"}`, http.StatusCreated))
	if question.ID <= 0 || question.Status != "open" || question.CreatedAt != question.UpdatedAt || question.Body != "# Markdown\n" {
		t.Fatalf("created question = %+v", question)
	}
	questionPath := fmt.Sprintf("/api/questions/%d", question.ID)
	statusPath, answersPath := questionPath+"/status", questionPath+"/answers"
	knowledgeRequest(t, e, http.MethodGet, "/api/questions/2147483648", alice, "", http.StatusBadRequest)
	knowledgeRequest(t, e, http.MethodGet, "/api/questions/0", alice, "", http.StatusBadRequest)
	knowledgeRequest(t, e, http.MethodGet, "/api/unknown", alice, "", http.StatusNotFound)
	knowledgeRequest(t, e, http.MethodGet, "/api/questions/abc", alice, "", http.StatusBadRequest)
	knowledgeRequest(t, e, http.MethodPatch, "/api/answers/2147483647", alice, `{"body":"text"}`, http.StatusNotFound)
	knowledgeRequest(t, e, http.MethodGet, "/api/questions/2147483647", alice, "", http.StatusNotFound)
	knowledgeRequest(t, e, http.MethodPost, "/api/questions/2147483647/answers", alice, `{"body":"text"}`, http.StatusNotFound)
	for _, json := range []string{``, `{}`, `null`, `[]`, `{"body":null}`, `{"title":"訂正","body":null}`, `{"status":"closed"}`, `{"title":123}`, `{"title":"a"} {}`} {
		knowledgeRequest(t, e, http.MethodPatch, questionPath, alice, json, http.StatusBadRequest)
	}
	knowledgeRequest(t, e, http.MethodPatch, questionPath, admin, `{"title":"他人の編集"}`, http.StatusForbidden)
	knowledgeRequest(t, e, http.MethodPatch, statusPath, bob, `{"status":"closed"}`, http.StatusForbidden)

	closed := decodeKnowledge[handler.Question](t, knowledgeRequest(t, e, http.MethodPatch, statusPath, admin, `{"status":"closed"}`, http.StatusOK))
	closedAgain := decodeKnowledge[handler.Question](t, knowledgeRequest(t, e, http.MethodPatch, statusPath, alice, `{"status":"closed"}`, http.StatusOK))
	if closed.Status != "closed" || closed.UpdatedAt == question.UpdatedAt || closedAgain.UpdatedAt != closed.UpdatedAt {
		t.Fatalf("close = %+v, repeated close = %+v", closed, closedAgain)
	}
	adminView := decodeKnowledge[handler.QuestionDetail](t, knowledgeRequest(t, e, http.MethodGet, questionPath, admin, "", http.StatusOK))
	if adminView.Permissions.CanEdit || !adminView.Permissions.CanChangeStatus || adminView.Answers == nil || len(adminView.Answers) != 0 {
		t.Fatalf("admin detail = %+v", adminView)
	}

	t.Run("concurrent edits preserve independent fields", func(t *testing.T) {
		t.Run("title", func(t *testing.T) {
			t.Parallel()
			knowledgeRequest(t, e, http.MethodPatch, questionPath, alice, `{"title":"訂正"}`, http.StatusOK)
		})
		t.Run("body", func(t *testing.T) {
			t.Parallel()
			knowledgeRequest(t, e, http.MethodPatch, questionPath, alice, `{"body":"  更新\n"}`, http.StatusOK)
		})
	})
	first := decodeKnowledge[handler.Answer](t, knowledgeRequest(t, e, http.MethodPost, answersPath, alice, `{"body":"自己回答"}`, http.StatusCreated))
	second := decodeKnowledge[handler.Answer](t, knowledgeRequest(t, e, http.MethodPost, answersPath, alice, `{"body":"追記"}`, http.StatusCreated))
	answerPath := fmt.Sprintf("/api/answers/%d", first.ID)
	knowledgeRequest(t, e, http.MethodPatch, answerPath, bob, `{"body":"他人の編集"}`, http.StatusForbidden)
	answer := decodeKnowledge[handler.Answer](t, knowledgeRequest(t, e, http.MethodPatch, answerPath, alice, `{"body":"訂正済み"}`, http.StatusOK))
	if answer.QuestionID != question.ID || answer.Body != "訂正済み" || answer.UpdatedAt == first.UpdatedAt {
		t.Fatalf("updated answer = %+v", answer)
	}
	knowledgeRequest(t, e, http.MethodPatch, "/api/me", alice, `{"displayName":"更新した名前"}`, http.StatusOK)
	reopened := decodeKnowledge[handler.Question](t, knowledgeRequest(t, e, http.MethodPatch, statusPath, alice, `{"status":"open"}`, http.StatusOK))
	if reopened.Status != "open" || reopened.Title != "訂正" || reopened.Body != "  更新\n" {
		t.Fatalf("reopened question = %+v", reopened)
	}

	largeBody := strings.Repeat("😀", 20000)
	payload, err := json.Marshal(map[string]string{"title": "新しい質問", "body": largeBody})
	if err != nil {
		t.Fatal(err)
	}
	latest := decodeKnowledge[handler.Question](t, knowledgeRequest(t, e, http.MethodPost, "/api/questions", bob, string(payload), http.StatusCreated))
	if latest.Body != largeBody {
		t.Fatal("maximum-length body was not preserved")
	}
	knowledgeRequest(t, e, http.MethodPatch, fmt.Sprintf("/api/questions/%d/status", latest.ID), bob, `{"status":"closed"}`, http.StatusOK)
	page := decodeKnowledge[handler.QuestionPage](t, knowledgeRequest(t, e, http.MethodGet, "/api/questions?pageSize=1", bob, "", http.StatusOK))
	if page.Page != 1 || page.PageSize != 1 || page.TotalCount != 2 || len(page.Items) != 1 || page.Items[0].ID != latest.ID || page.Items[0].Status != "closed" {
		t.Fatalf("newest page = %+v", page)
	}
	page = decodeKnowledge[handler.QuestionPage](t, knowledgeRequest(t, e, http.MethodGet, "/api/questions?page=3&pageSize=1", bob, "", http.StatusOK))
	if page.Page != 3 || page.TotalCount != 2 || page.Items == nil || len(page.Items) != 0 {
		t.Fatalf("out-of-range page = %+v", page)
	}

	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopenedDB := testutil.ConnectDB(t, dsn)
	t.Cleanup(func() { _ = reopenedDB.Close() })
	restarted := knowledgeTestRouter(t, reopenedDB)
	detail := decodeKnowledge[handler.QuestionDetail](t, knowledgeRequest(t, restarted, http.MethodGet, questionPath, alice, "", http.StatusOK))
	if detail.Title != "訂正" || detail.Body != "  更新\n" || detail.Author.DisplayName != "更新した名前" || !detail.Permissions.CanEdit {
		t.Fatalf("persisted question = %+v", detail)
	}
	if len(detail.Answers) != 2 || detail.Answers[0].ID != first.ID || detail.Answers[1].ID != second.ID ||
		detail.Answers[0].Body != "訂正済み" || detail.Answers[0].Author.DisplayName != "更新した名前" || !detail.Answers[0].Permissions.CanEdit {
		t.Fatalf("persisted answers = %+v", detail.Answers)
	}
}

func knowledgeTestRouter(t *testing.T, db *sqlx.DB) *echo.Echo {
	t.Helper()
	e := echo.New()
	h := handler.New(db, map[string]bool{admin: true})
	e.Use(h.RequireMember)
	h.RegisterRoutes(e)
	// 本番と同じく、画面配信用のルートがあっても /api が奪われないことを確かめる。
	e.GET("/*", func(c echo.Context) error { return c.String(http.StatusOK, "index.html") })
	return e
}

type apiError struct {
	Message string `json:"message"`
}

func knowledgeRequest(t *testing.T, e *echo.Echo, method, path, member, body string, status int) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	}
	if member != "" {
		req.Header.Set(handler.HeaderForwardedUser, member)
	}
	res := httptest.NewRecorder()
	e.ServeHTTP(res, req)
	if res.Code != status {
		t.Fatalf("%s %s as %s returned %d, want %d: %s", method, path, member, res.Code, status, res.Body)
	}
	if method == http.MethodGet && status == http.StatusOK && strings.HasPrefix(path, "/api/") {
		if got := res.Header().Get(echo.HeaderCacheControl); got != "private, no-store" {
			t.Fatalf("%s %s returned Cache-Control %q, want private, no-store", method, path, got)
		}
	}
	if status >= 400 && decodeKnowledge[apiError](t, res).Message == "" {
		t.Fatalf("%s %s returned an empty error message", method, path)
	}
	return res
}

func decodeKnowledge[T any](t *testing.T, res *httptest.ResponseRecorder) T {
	t.Helper()
	var value T
	if err := json.Unmarshal(res.Body.Bytes(), &value); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	return value
}
