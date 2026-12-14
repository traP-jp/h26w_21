package handler_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/traP-jp/h26w_21/server/handler"
)

func TestQuestionPaginationWithMySQL(t *testing.T) {
	db, _ := startTestDatabase(t)
	e := testRouter(db)
	emptyResponse := apiRequest(t, e, http.MethodGet, "/api/questions", alice, "", http.StatusOK)
	empty := decodeResponse[handler.QuestionPage](t, emptyResponse)
	if empty.Page != 1 || empty.PageSize != 20 || empty.Total != 0 || empty.Items == nil || len(empty.Items) != 0 {
		t.Fatalf("initial page = %+v", empty)
	}
	fields := decodeResponse[map[string]json.RawMessage](t, emptyResponse)
	if string(fields["total"]) != "0" || fields["totalCount"] != nil {
		t.Fatalf("expected only total as the count field, got %s", emptyResponse.Body)
	}

	postQuestion(t, e, alice, `{"title":"最初の質問","body":"本文","category":"日常"}`)
	largeBody := strings.Repeat("😀", 20000)
	payload, err := json.Marshal(map[string]string{"title": "新しい質問", "body": largeBody, "category": "日常"})
	if err != nil {
		t.Fatal(err)
	}
	latest := postQuestion(t, e, bob, string(payload))
	if latest.Body != largeBody {
		t.Fatal("maximum-length body was not preserved")
	}
	apiRequest(t, e, http.MethodPatch, fmt.Sprintf("/api/questions/%d/status", latest.ID), bob, `{"status":"closed"}`, http.StatusOK)
	page := decodeResponse[handler.QuestionPage](t, apiRequest(t, e, http.MethodGet, "/api/questions?pageSize=1", bob, "", http.StatusOK))
	if page.Page != 1 || page.PageSize != 1 || page.Total != 2 || len(page.Items) != 1 || page.Items[0].ID != latest.ID || page.Items[0].Status != "closed" {
		t.Fatalf("newest page = %+v", page)
	}
	page = decodeResponse[handler.QuestionPage](t, apiRequest(t, e, http.MethodGet, "/api/questions?page=3&pageSize=1", bob, "", http.StatusOK))
	if page.Page != 3 || page.Total != 2 || page.Items == nil || len(page.Items) != 0 {
		t.Fatalf("out-of-range page = %+v", page)
	}
}

func TestQuestionLifecycleWithMySQL(t *testing.T) {
	db, dsn := startTestDatabase(t)
	e := testRouter(db)
	apiRequest(t, e, http.MethodGet, "/api/questions/2147483647", alice, "", http.StatusNotFound)

	question := postQuestion(t, e, alice, `{"title":"質問","body":"# Markdown\n","category":"日常"}`)
	if question.ID <= 0 || question.Status != "open" || question.CreatedAt != question.UpdatedAt || question.Body != "# Markdown\n" {
		t.Fatalf("created question = %+v", question)
	}
	path := fmt.Sprintf("/api/questions/%d", question.ID)
	statusPath := path + "/status"
	apiRequest(t, e, http.MethodPatch, path, admin, `{"title":"他人の編集"}`, http.StatusForbidden)
	apiRequest(t, e, http.MethodPatch, statusPath, bob, `{"status":"closed"}`, http.StatusForbidden)

	closed := decodeResponse[handler.Question](t, apiRequest(t, e, http.MethodPatch, statusPath, admin, `{"status":"closed"}`, http.StatusOK))
	closedAgain := decodeResponse[handler.Question](t, apiRequest(t, e, http.MethodPatch, statusPath, alice, `{"status":"closed"}`, http.StatusOK))
	if closed.Status != "closed" || closed.UpdatedAt == question.UpdatedAt || closedAgain.UpdatedAt != closed.UpdatedAt {
		t.Fatalf("close = %+v, repeated close = %+v", closed, closedAgain)
	}
	adminView := decodeResponse[handler.QuestionDetail](t, apiRequest(t, e, http.MethodGet, path, admin, "", http.StatusOK))
	if adminView.Permissions.CanEdit || !adminView.Permissions.CanChangeStatus || adminView.Answers == nil || len(adminView.Answers) != 0 {
		t.Fatalf("admin detail = %+v", adminView)
	}

	t.Run("concurrent edits preserve independent fields", func(t *testing.T) {
		t.Run("title", func(t *testing.T) {
			t.Parallel()
			apiRequest(t, e, http.MethodPatch, path, alice, `{"title":"訂正"}`, http.StatusOK)
		})
		t.Run("body", func(t *testing.T) {
			t.Parallel()
			apiRequest(t, e, http.MethodPatch, path, alice, `{"body":"  更新\n"}`, http.StatusOK)
		})
	})
	reopened := decodeResponse[handler.Question](t, apiRequest(t, e, http.MethodPatch, statusPath, alice, `{"status":"open"}`, http.StatusOK))
	if reopened.Status != "open" || reopened.Title != "訂正" || reopened.Body != "  更新\n" {
		t.Fatalf("reopened question = %+v", reopened)
	}

	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	restarted := testRouter(connectTestDatabase(t, dsn))
	detail := decodeResponse[handler.QuestionDetail](t, apiRequest(t, restarted, http.MethodGet, path, alice, "", http.StatusOK))
	if detail.Title != reopened.Title || detail.Body != reopened.Body || detail.Status != reopened.Status || !detail.Permissions.CanEdit {
		t.Fatalf("persisted question = %+v", detail)
	}
}
