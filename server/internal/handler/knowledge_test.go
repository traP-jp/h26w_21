package handler_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"

	"github.com/jmoiron/sqlx"
	"github.com/labstack/echo/v4"

	"github.com/cp-20/web-mini-template/server/internal/gen/openapi"
	"github.com/cp-20/web-mini-template/server/internal/handler"
	"github.com/cp-20/web-mini-template/server/internal/middleware/authx"
)

const (
	alice = "mock-alice"
	bob   = "mock-bob"
	admin = "mock-admin"
)

func TestKnowledgeAPIWithMySQL(t *testing.T) {
	t.Parallel()
	dsn := startMySQL(t, context.Background())
	db := connectDBWithRetry(t, dsn)
	t.Cleanup(func() { _ = db.Close() })
	for _, path := range []string{
		"../../migrations/000001_init.up.sql",
		"../../migrations/000002_knowledge.up.sql",
		"../../migrations/000003_question_interests.up.sql",
	} {
		script, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		if _, err := db.Exec(string(script)); err != nil {
			t.Fatal(err)
		}
	}

	e := knowledgeTestRouter(t, db)
	for _, id := range []string{"", "unknown", "Mock-alice"} {
		knowledgeRequest(t, e, http.MethodGet, "/api/questions", id, "", http.StatusUnauthorized)
	}
	profile := decodeKnowledge[openapi.MemberProfile](t, knowledgeRequest(t, e, http.MethodGet, "/api/me", alice, "", http.StatusOK))
	if profile.TraqId != alice || string(profile.DisplayName) != alice {
		t.Fatalf("initial profile = %+v", profile)
	}
	empty := decodeKnowledge[openapi.QuestionPage](t, knowledgeRequest(t, e, http.MethodGet, "/api/questions", alice, "", http.StatusOK))
	if empty.Page != 1 || empty.PageSize != 20 || empty.TotalCount != 0 || empty.Items == nil || len(empty.Items) != 0 {
		t.Fatalf("initial page = %+v", empty)
	}

	knowledgeRequest(t, e, http.MethodPost, "/api/questions", alice, `{"title":"\u3000","body":"text"}`, http.StatusBadRequest)
	knowledgeRequest(t, e, http.MethodGet, "/api/questions?page=0", alice, "", http.StatusBadRequest)
	knowledgeRequest(t, e, http.MethodGet, "/api/questions?pageSize=101", alice, "", http.StatusBadRequest)
	question := decodeKnowledge[openapi.Question](t, knowledgeRequest(t, e, http.MethodPost, "/api/questions", alice, `{"title":"質問","body":"# Markdown\n"}`, http.StatusCreated))
	if question.ID <= 0 || question.Status != openapi.QuestionStatusOpen || question.CreatedAt != question.UpdatedAt || question.Body != "# Markdown\n" {
		t.Fatalf("created question = %+v", question)
	}
	questionPath := fmt.Sprintf("/api/questions/%d", question.ID)
	statusPath, answersPath := questionPath+"/status", questionPath+"/answers"
	knowledgeRequest(t, e, http.MethodGet, "/api/questions/2147483648", alice, "", http.StatusBadRequest)
	knowledgeRequest(t, e, http.MethodGet, "/api/questions/2147483647", alice, "", http.StatusNotFound)
	knowledgeRequest(t, e, http.MethodPost, "/api/questions/2147483647/answers", alice, `{"body":"text"}`, http.StatusNotFound)
	for _, json := range []string{`{}`, `null`, `{"body":null}`, `{"status":"closed"}`} {
		knowledgeRequest(t, e, http.MethodPatch, questionPath, alice, json, http.StatusBadRequest)
	}
	knowledgeRequest(t, e, http.MethodPatch, questionPath, admin, `{"title":"他人の編集"}`, http.StatusForbidden)
	knowledgeRequest(t, e, http.MethodPatch, statusPath, bob, `{"status":"closed"}`, http.StatusForbidden)

	closed := decodeKnowledge[openapi.Question](t, knowledgeRequest(t, e, http.MethodPatch, statusPath, admin, `{"status":"closed"}`, http.StatusOK))
	closedAgain := decodeKnowledge[openapi.Question](t, knowledgeRequest(t, e, http.MethodPatch, statusPath, alice, `{"status":"closed"}`, http.StatusOK))
	if closed.Status != openapi.QuestionStatusClosed || closed.UpdatedAt == question.UpdatedAt || closedAgain.UpdatedAt != closed.UpdatedAt {
		t.Fatalf("close = %+v, repeated close = %+v", closed, closedAgain)
	}
	adminView := decodeKnowledge[openapi.QuestionDetail](t, knowledgeRequest(t, e, http.MethodGet, questionPath, admin, "", http.StatusOK))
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
	first := decodeKnowledge[openapi.Answer](t, knowledgeRequest(t, e, http.MethodPost, answersPath, alice, `{"body":"自己回答"}`, http.StatusCreated))
	second := decodeKnowledge[openapi.Answer](t, knowledgeRequest(t, e, http.MethodPost, answersPath, alice, `{"body":"追記"}`, http.StatusCreated))
	answerPath := fmt.Sprintf("/api/answers/%d", first.ID)
	knowledgeRequest(t, e, http.MethodPatch, answerPath, bob, `{"body":"他人の編集"}`, http.StatusForbidden)
	answer := decodeKnowledge[openapi.Answer](t, knowledgeRequest(t, e, http.MethodPatch, answerPath, alice, `{"body":"訂正済み"}`, http.StatusOK))
	if answer.QuestionId != question.ID || answer.Body != "訂正済み" || answer.UpdatedAt == first.UpdatedAt {
		t.Fatalf("updated answer = %+v", answer)
	}
	knowledgeRequest(t, e, http.MethodPatch, "/api/me", alice, `{"displayName":"更新した名前"}`, http.StatusOK)
	reopened := decodeKnowledge[openapi.Question](t, knowledgeRequest(t, e, http.MethodPatch, statusPath, alice, `{"status":"open"}`, http.StatusOK))
	if reopened.Status != openapi.QuestionStatusOpen || reopened.Title != "訂正" || reopened.Body != "  更新\n" {
		t.Fatalf("reopened question = %+v", reopened)
	}

	largeBody := strings.Repeat("😀", 20000)
	payload, err := json.Marshal(map[string]string{"title": "新しい質問", "body": largeBody})
	if err != nil {
		t.Fatal(err)
	}
	latest := decodeKnowledge[openapi.Question](t, knowledgeRequest(t, e, http.MethodPost, "/api/questions", bob, string(payload), http.StatusCreated))
	if latest.Body != openapi.PostBody(largeBody) {
		t.Fatal("maximum-length body was not preserved")
	}
	knowledgeRequest(t, e, http.MethodPatch, fmt.Sprintf("/api/questions/%d/status", latest.ID), bob, `{"status":"closed"}`, http.StatusOK)
	page := decodeKnowledge[openapi.QuestionPage](t, knowledgeRequest(t, e, http.MethodGet, "/api/questions?pageSize=1", bob, "", http.StatusOK))
	if page.Page != 1 || page.PageSize != 1 || page.TotalCount != 2 || len(page.Items) != 1 || page.Items[0].ID != latest.ID || page.Items[0].Status != openapi.QuestionStatusClosed {
		t.Fatalf("newest page = %+v", page)
	}
	page = decodeKnowledge[openapi.QuestionPage](t, knowledgeRequest(t, e, http.MethodGet, "/api/questions?page=3&pageSize=1", bob, "", http.StatusOK))
	if page.Page != 3 || page.TotalCount != 2 || page.Items == nil || len(page.Items) != 0 {
		t.Fatalf("out-of-range page = %+v", page)
	}

	t.Run("question interest", func(t *testing.T) {
		testQuestionInterest(t, e, reopened, latest.ID)
	})

	knowledgeRequest(t, e, http.MethodPost, "/initialize", "", "", http.StatusNoContent)
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	reopenedDB := connectDBWithRetry(t, dsn)
	t.Cleanup(func() { _ = reopenedDB.Close() })
	restarted := knowledgeTestRouter(t, reopenedDB)
	detail := decodeKnowledge[openapi.QuestionDetail](t, knowledgeRequest(t, restarted, http.MethodGet, questionPath, alice, "", http.StatusOK))
	if detail.Title != "訂正" || detail.Body != "  更新\n" || detail.Author.DisplayName != "更新した名前" || !detail.Permissions.CanEdit {
		t.Fatalf("persisted question = %+v", detail)
	}
	if detail.Interested || detail.InterestCount != 1 {
		t.Fatalf("persisted question interest = (%v, %d)", detail.Interested, detail.InterestCount)
	}
	if len(detail.Answers) != 2 || detail.Answers[0].ID != first.ID || detail.Answers[1].ID != second.ID ||
		detail.Answers[0].Body != "訂正済み" || detail.Answers[0].Author.DisplayName != "更新した名前" || !detail.Answers[0].Permissions.CanEdit {
		t.Fatalf("persisted answers = %+v", detail.Answers)
	}
}

func testQuestionInterest(t *testing.T, e *echo.Echo, question openapi.Question, latestID openapi.PostId) {
	t.Helper()
	questionPath := fmt.Sprintf("/api/questions/%d", question.ID)
	interestPath := questionPath + "/interest"
	membersPath := questionPath + "/interested-members"
	latestInterestPath := fmt.Sprintf("/api/questions/%d/interest", latestID)

	for _, method := range []string{http.MethodPost, http.MethodDelete} {
		knowledgeRequest(t, e, method, interestPath, "", "", http.StatusUnauthorized)
		knowledgeRequest(t, e, method, "/api/questions/0/interest", alice, "", http.StatusBadRequest)
		knowledgeRequest(t, e, method, "/api/questions/2147483647/interest", alice, "", http.StatusNotFound)
	}
	knowledgeRequest(t, e, http.MethodGet, membersPath, "", "", http.StatusUnauthorized)
	knowledgeRequest(t, e, http.MethodGet, "/api/questions/2147483647/interested-members", alice, "", http.StatusNotFound)
	for _, member := range []string{bob, admin} {
		knowledgeRequest(t, e, http.MethodGet, membersPath, member, "", http.StatusForbidden)
	}
	empty := decodeKnowledge[openapi.InterestedMembers](t, knowledgeRequest(t, e, http.MethodGet, membersPath, alice, "", http.StatusOK))
	if empty.Items == nil || len(empty.Items) != 0 {
		t.Fatalf("initial interested members = %+v", empty.Items)
	}

	counts := make(chan openapi.InterestCount, 2)
	t.Run("concurrent adds from different members", func(t *testing.T) {
		for _, member := range []string{alice, bob} {
			t.Run(member, func(t *testing.T) {
				t.Parallel()
				got := decodeKnowledge[openapi.QuestionInterest](t, knowledgeRequest(t, e, http.MethodPost, interestPath, member, "", http.StatusOK))
				if got.ID != question.ID || !got.Interested {
					t.Fatalf("added interest = %+v", got)
				}
				counts <- got.InterestCount
			})
		}
	})
	close(counts)
	observed := make(map[openapi.InterestCount]bool)
	for count := range counts {
		observed[count] = true
	}
	if !observed[1] || !observed[2] {
		t.Fatalf("concurrent response counts = %v, want 1 and 2", observed)
	}

	expectInterest := func(method, path, member string, count openapi.InterestCount) {
		t.Helper()
		got := decodeKnowledge[openapi.QuestionInterest](t, knowledgeRequest(t, e, method, path, member, "", http.StatusOK))
		if got.Interested != openapi.Interested(method == http.MethodPost) || got.InterestCount != count {
			t.Fatalf("%s %s as %s returned %+v, want count %d", method, path, member, got, count)
		}
	}
	expectInterest(http.MethodPost, interestPath, bob, 2)
	members := decodeKnowledge[openapi.InterestedMembers](t, knowledgeRequest(t, e, http.MethodGet, membersPath, alice, "", http.StatusOK))
	if len(members.Items) != 2 || members.Items[0] != (openapi.MemberProfile{TraqId: alice, DisplayName: "更新した名前"}) ||
		members.Items[1] != (openapi.MemberProfile{TraqId: bob, DisplayName: bob}) {
		t.Fatalf("interested members = %+v", members.Items)
	}
	detail := decodeKnowledge[openapi.QuestionDetail](t, knowledgeRequest(t, e, http.MethodGet, questionPath, admin, "", http.StatusOK))
	if detail.Interested || detail.InterestCount != 2 || detail.UpdatedAt != question.UpdatedAt {
		t.Fatalf("question detail after interest = %+v", detail)
	}

	expectInterest(http.MethodPost, latestInterestPath, bob, 1)
	page := decodeKnowledge[openapi.QuestionPage](t, knowledgeRequest(t, e, http.MethodGet, "/api/questions?sort=interest&pageSize=1", bob, "", http.StatusOK))
	if len(page.Items) != 1 || page.Items[0].ID != question.ID || !page.Items[0].Interested || page.Items[0].InterestCount != 2 {
		t.Fatalf("first interest page = %+v", page)
	}
	expectInterest(http.MethodDelete, interestPath, alice, 1)
	expectInterest(http.MethodDelete, interestPath, alice, 1)
	tied := decodeKnowledge[openapi.QuestionPage](t, knowledgeRequest(t, e, http.MethodGet, "/api/questions?sort=interest", alice, "", http.StatusOK))
	if len(tied.Items) != 2 || tied.Items[0].ID != latestID || tied.Items[0].Interested || tied.Items[1].Interested {
		t.Fatalf("tied interest sort = %+v", tied)
	}
	expectInterest(http.MethodDelete, latestInterestPath, bob, 0)
	fallback := decodeKnowledge[openapi.QuestionPage](t, knowledgeRequest(t, e, http.MethodGet, "/api/questions?sort=updated", alice, "", http.StatusOK))
	if len(fallback.Items) != 2 || fallback.Items[0].ID != latestID || fallback.Items[1].InterestCount != 1 {
		t.Fatalf("fallback sort = %+v", fallback)
	}
}

func knowledgeTestRouter(t *testing.T, db *sqlx.DB) *echo.Echo {
	t.Helper()
	e := echo.New()
	e.Use(authx.Soft())
	h := handler.New(db)
	e.POST("/initialize", h.InitializeEcho)
	if err := handler.RegisterKnowledgeAPI(e, h, alice+","+bob+","+admin, admin); err != nil {
		t.Fatal(err)
	}
	return e
}

func knowledgeRequest(t *testing.T, e *echo.Echo, method, path, member, body string, status int) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	}
	if member != "" {
		req.Header.Set(authx.HeaderForwardedUser, member)
	}
	res := httptest.NewRecorder()
	e.ServeHTTP(res, req)
	if res.Code != status {
		t.Fatalf("%s %s as %s returned %d, want %d: %s", method, path, member, res.Code, status, res.Body)
	}
	if status >= 400 && decodeKnowledge[openapi.ApiError](t, res).Message == "" {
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
