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
	apiRequest(t, e, http.MethodPatch, path, admin, `{"title":"他人の編集"}`, http.StatusForbidden)
	apiRequest(t, e, http.MethodPatch, path+"/status", alice, `{"status":"closed"}`, http.StatusOK)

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
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	restarted := testRouter(connectTestDatabase(t, dsn))
	detail := decodeResponse[handler.QuestionDetail](t, apiRequest(t, restarted, http.MethodGet, path, alice, "", http.StatusOK))
	if detail.Title != "訂正" || detail.Body != "  更新\n" || detail.Status != "closed" || !detail.Permissions.CanEdit ||
		detail.Answers == nil || len(detail.Answers) != 0 {
		t.Fatalf("persisted question = %+v", detail)
	}
}

func TestQuestionStatusWithMySQL(t *testing.T) {
	t.Run("author can close and cannot reopen", func(t *testing.T) {
		db, _ := startTestDatabase(t)
		e := testRouter(db)
		question := postQuestion(t, e, alice, `{"title":"質問","body":"本文","category":"日常"}`)
		path := fmt.Sprintf("/api/questions/%d", question.ID)

		detail := decodeResponse[handler.QuestionDetail](t, apiRequest(t, e, http.MethodGet, path, alice, "", http.StatusOK))
		if !detail.Permissions.CanEdit || !detail.Permissions.CanChangeStatus {
			t.Fatalf("author permissions before closing = %+v", detail.Permissions)
		}
		apiRequest(t, e, http.MethodPatch, path+"/status", alice, `{"status":"open"}`, http.StatusForbidden)

		closed := decodeResponse[handler.QuestionStatusUpdate](t, apiRequest(t, e, http.MethodPatch, path+"/status", alice, `{"status":"closed"}`, http.StatusOK))
		if closed.Status != "closed" || closed.UpdatedAt == question.UpdatedAt || !closed.Permissions.CanEdit || closed.Permissions.CanChangeStatus {
			t.Fatalf("closed question = %+v", closed)
		}
		closedAgain := decodeResponse[handler.QuestionStatusUpdate](t, apiRequest(t, e, http.MethodPatch, path+"/status", alice, `{"status":"closed"}`, http.StatusOK))
		if closedAgain != closed {
			t.Fatalf("repeated close = %+v, want %+v", closedAgain, closed)
		}
		apiRequest(t, e, http.MethodPatch, path+"/status", alice, `{"status":"open"}`, http.StatusForbidden)
		detail = decodeResponse[handler.QuestionDetail](t, apiRequest(t, e, http.MethodGet, path, alice, "", http.StatusOK))
		if detail.Question != closed.Question || detail.Permissions != closed.Permissions {
			t.Fatalf("question after denied reopen = %+v, want %+v", detail, closed)
		}
	})

	t.Run("admin can close and reopen another member's question", func(t *testing.T) {
		db, _ := startTestDatabase(t)
		e := testRouter(db)
		question := postQuestion(t, e, alice, `{"title":"質問","body":"本文","category":"日常"}`)
		path := fmt.Sprintf("/api/questions/%d", question.ID)

		closed := decodeResponse[handler.QuestionStatusUpdate](t, apiRequest(t, e, http.MethodPatch, path+"/status", admin, `{"status":"closed"}`, http.StatusOK))
		if closed.Status != "closed" || closed.Permissions.CanEdit || !closed.Permissions.CanChangeStatus {
			t.Fatalf("question closed by admin = %+v", closed)
		}
		adminView := decodeResponse[handler.QuestionDetail](t, apiRequest(t, e, http.MethodGet, path, admin, "", http.StatusOK))
		if adminView.Permissions != closed.Permissions {
			t.Fatalf("admin permissions = %+v, want %+v", adminView.Permissions, closed.Permissions)
		}
		apiRequest(t, e, http.MethodPatch, path+"/status", alice, `{"status":"open"}`, http.StatusForbidden)
		reopened := decodeResponse[handler.QuestionStatusUpdate](t, apiRequest(t, e, http.MethodPatch, path+"/status", admin, `{"status":"open"}`, http.StatusOK))
		if reopened.Status != "open" || reopened.UpdatedAt == closed.UpdatedAt || reopened.Permissions != closed.Permissions {
			t.Fatalf("question reopened by admin = %+v", reopened)
		}
		reopenedAgain := decodeResponse[handler.QuestionStatusUpdate](t, apiRequest(t, e, http.MethodPatch, path+"/status", admin, `{"status":"open"}`, http.StatusOK))
		if reopenedAgain != reopened {
			t.Fatalf("repeated reopen = %+v, want %+v", reopenedAgain, reopened)
		}
	})

	t.Run("admin retains permissions when closing and reopening own question", func(t *testing.T) {
		db, _ := startTestDatabase(t)
		e := testRouter(db)
		question := postQuestion(t, e, admin, `{"title":"質問","body":"本文","category":"SysAd"}`)
		path := fmt.Sprintf("/api/questions/%d", question.ID)
		want := handler.QuestionPermissions{CanEdit: true, CanChangeStatus: true}

		closed := decodeResponse[handler.QuestionStatusUpdate](t, apiRequest(t, e, http.MethodPatch, path+"/status", admin, `{"status":"closed"}`, http.StatusOK))
		if closed.Status != "closed" || closed.Category != "SysAd" || closed.Permissions != want {
			t.Fatalf("closed question = %+v, want status closed, category SysAd, and permissions %+v", closed, want)
		}
		reopened := decodeResponse[handler.QuestionStatusUpdate](t, apiRequest(t, e, http.MethodPatch, path+"/status", admin, `{"status":"open"}`, http.StatusOK))
		if reopened.Status != "open" || reopened.Category != "SysAd" || reopened.Permissions != want {
			t.Fatalf("reopened question = %+v, want status open, category SysAd, and permissions %+v", reopened, want)
		}
	})

	t.Run("other members have no permission to change status", func(t *testing.T) {
		db, _ := startTestDatabase(t)
		e := testRouter(db)
		question := postQuestion(t, e, alice, `{"title":"質問","body":"本文","category":"日常"}`)
		path := fmt.Sprintf("/api/questions/%d", question.ID)

		detail := decodeResponse[handler.QuestionDetail](t, apiRequest(t, e, http.MethodGet, path, bob, "", http.StatusOK))
		if detail.Permissions.CanEdit || detail.Permissions.CanChangeStatus {
			t.Fatalf("other member permissions = %+v", detail.Permissions)
		}
		apiRequest(t, e, http.MethodPatch, path+"/status", bob, `{"status":"closed"}`, http.StatusForbidden)
		apiRequest(t, e, http.MethodPatch, path+"/status", alice, `{"status":"closed"}`, http.StatusOK)
		apiRequest(t, e, http.MethodPatch, path+"/status", bob, `{"status":"open"}`, http.StatusForbidden)
	})

	t.Run("question does not exist", func(t *testing.T) {
		db, _ := startTestDatabase(t)
		e := testRouter(db)
		apiRequest(t, e, http.MethodPatch, "/api/questions/2147483647/status", admin, `{"status":"closed"}`, http.StatusNotFound)
		apiRequest(t, e, http.MethodPatch, "/api/questions/2147483647/status", admin, `{"status":"open"}`, http.StatusNotFound)
	})
}
