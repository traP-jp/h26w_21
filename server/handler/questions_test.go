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
	if empty.Page != 1 || empty.PageSize != 20 || empty.Total != 0 || empty.UnansweredCount != 0 || empty.Items == nil || len(empty.Items) != 0 {
		t.Fatalf("initial page = %+v", empty)
	}
	fields := decodeResponse[map[string]json.RawMessage](t, emptyResponse)
	if string(fields["total"]) != "0" || fields["totalCount"] != nil || string(fields["unansweredCount"]) != "0" {
		t.Fatalf("expected total and unansweredCount, got %s", emptyResponse.Body)
	}

	first := postQuestion(t, e, alice, `{"title":"最初の質問","body":"本文","category":"programming"}`)
	largeBody := strings.Repeat("😀", 20000)
	payload, err := json.Marshal(map[string]string{"title": "新しい質問", "body": largeBody, "category": "programming"})
	if err != nil {
		t.Fatal(err)
	}
	latest := postQuestion(t, e, bob, string(payload))
	if latest.Body != largeBody {
		t.Fatal("maximum-length body was not preserved")
	}
	apiRequest(t, e, http.MethodPost, fmt.Sprintf("/api/questions/%d/close", latest.ID), bob, "", http.StatusOK)
	// open かつ未回答は first のみなので unansweredCount == 1
	page := decodeResponse[handler.QuestionPage](t, apiRequest(t, e, http.MethodGet, "/api/questions?pageSize=1", bob, "", http.StatusOK))
	if page.Page != 1 || page.PageSize != 1 || page.Total != 2 || page.UnansweredCount != 1 ||
		len(page.Items) != 1 || page.Items[0].ID != latest.ID || page.Items[0].Body != largeBody ||
		page.Items[0].Status != "closed" || page.Items[0].Tags == nil ||
		page.Items[0].Stamps == nil || len(page.Items[0].Stamps) != 0 {
		t.Fatalf("newest page = %+v", page)
	}
	// first に回答を付けると open な未回答が 0 件になる
	apiRequest(t, e, http.MethodPost, fmt.Sprintf("/api/questions/%d/answers", first.ID), bob, `{"body":"回答"}`, http.StatusCreated)
	page = decodeResponse[handler.QuestionPage](t, apiRequest(t, e, http.MethodGet, "/api/questions?page=3&pageSize=1", bob, "", http.StatusOK))
	if page.Page != 3 || page.Total != 2 || page.UnansweredCount != 0 || page.Items == nil || len(page.Items) != 0 {
		t.Fatalf("out-of-range page = %+v", page)
	}
}

func TestQuestionLifecycleWithMySQL(t *testing.T) {
	db, dsn := startTestDatabase(t)
	e := testRouter(db)
	apiRequest(t, e, http.MethodGet, "/api/questions/2147483647", alice, "", http.StatusNotFound)

	question := postQuestion(t, e, alice, `{"title":"質問","body":"# Markdown\n","category":"programming"}`)
	if question.ID <= 0 || question.Status != "open" || question.CreatedAt != question.UpdatedAt ||
		question.CreatedAt != question.LastActivityAt || question.AnswerCount != 0 ||
		question.Tags == nil || len(question.Tags) != 0 || question.Body != "# Markdown\n" {
		t.Fatalf("created question = %+v", question)
	}
	path := fmt.Sprintf("/api/questions/%d", question.ID)
	apiRequest(t, e, http.MethodPatch, path, bob, `{"title":"他人の編集"}`, http.StatusForbidden)
	closed := decodeResponse[handler.ClosedQuestion](t, apiRequest(t, e, http.MethodPost, path+"/close", alice, "", http.StatusOK))
	if closed.UpdatedAt <= question.UpdatedAt || closed.LastActivityAt != question.LastActivityAt {
		t.Fatalf("close timestamps = %+v, created = %+v", closed, question)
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
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	restarted := testRouter(connectTestDatabase(t, dsn))
	detail := decodeResponse[handler.QuestionDetail](t, apiRequest(t, restarted, http.MethodGet, path, alice, "", http.StatusOK))
	if detail.Title != "訂正" || detail.Body != "  更新\n" || detail.Status != "closed" ||
		!detail.Permissions.IsAuthor || detail.Permissions.CanClose ||
		detail.LastActivityAt <= question.LastActivityAt || detail.UpdatedAt != detail.LastActivityAt ||
		detail.Answers == nil || len(detail.Answers) != 0 {
		t.Fatalf("persisted question = %+v", detail)
	}
	// 同じ内容の再送では updatedAt / lastActivityAt を維持する。
	repeated := decodeResponse[handler.Question](t, apiRequest(t, restarted, http.MethodPatch, path, alice, `{"title":"訂正","body":"  更新\n","category":"programming"}`, http.StatusOK))
	if repeated.UpdatedAt != detail.UpdatedAt || repeated.LastActivityAt != detail.LastActivityAt {
		t.Fatalf("repeated patch changed timestamps: %+v vs %+v", repeated, detail.Question)
	}
}

func TestQuestionWhitespaceBodyWithMySQL(t *testing.T) {
	db, _ := startTestDatabase(t)
	e := testRouter(db)

	const initialBody = " \t\n\u3000"
	created := postQuestion(t, e, alice, `{"title":"空白本文の質問","body":" \t\n\u3000","category":"programming"}`)
	if created.Body != initialBody {
		t.Fatalf("created body = %q, want %q", created.Body, initialBody)
	}

	path := fmt.Sprintf("/api/questions/%d", created.ID)
	apiRequest(t, e, http.MethodPatch, path, alice, `{"body":""}`, http.StatusBadRequest)
	apiRequest(t, e, http.MethodPatch, path, alice, `{"title":" \u3000"}`, http.StatusBadRequest)

	updated := decodeResponse[handler.Question](t, apiRequest(t, e, http.MethodPatch, path, alice, `{"body":"   "}`, http.StatusOK))
	if updated.Body != "   " || updated.UpdatedAt <= created.UpdatedAt || updated.LastActivityAt <= created.LastActivityAt {
		t.Fatalf("updated question = %+v, created = %+v", updated, created)
	}

	detail := decodeResponse[handler.QuestionDetail](t, apiRequest(t, e, http.MethodGet, path, alice, "", http.StatusOK))
	if detail.Body != "   " {
		t.Fatalf("persisted body = %q, want %q", detail.Body, "   ")
	}
}

func TestQuestionCloseWithMySQL(t *testing.T) {
	t.Run("author can close and repeated close keeps timestamps", func(t *testing.T) {
		db, _ := startTestDatabase(t)
		e := testRouter(db)
		question := postQuestion(t, e, alice, `{"title":"質問","body":"本文","category":"programming"}`)
		path := fmt.Sprintf("/api/questions/%d", question.ID)

		detail := decodeResponse[handler.QuestionDetail](t, apiRequest(t, e, http.MethodGet, path, alice, "", http.StatusOK))
		if !detail.Permissions.IsAuthor || !detail.Permissions.CanClose {
			t.Fatalf("author permissions before closing = %+v", detail.Permissions)
		}

		closed := decodeResponse[handler.ClosedQuestion](t, apiRequest(t, e, http.MethodPost, path+"/close", alice, "", http.StatusOK))
		wantPerm := handler.QuestionPermissions{IsAuthor: true, CanClose: false}
		if closed.Status != "closed" || closed.UpdatedAt <= question.UpdatedAt ||
			closed.LastActivityAt != question.LastActivityAt || closed.Permissions != wantPerm {
			t.Fatalf("closed question = %+v", closed)
		}
		closedAgain := decodeResponse[handler.ClosedQuestion](t, apiRequest(t, e, http.MethodPost, path+"/close", alice, "", http.StatusOK))
		if closedAgain.Question.UpdatedAt != closed.Question.UpdatedAt ||
			closedAgain.Question.LastActivityAt != closed.Question.LastActivityAt ||
			closedAgain.Permissions != wantPerm {
			t.Fatalf("repeated close = %+v, want %+v", closedAgain, closed)
		}
		detail = decodeResponse[handler.QuestionDetail](t, apiRequest(t, e, http.MethodGet, path, alice, "", http.StatusOK))
		if detail.Question.Status != "closed" || detail.Permissions != wantPerm {
			t.Fatalf("question after close = %+v, want %+v", detail, closed)
		}
	})

	t.Run("other members cannot close even after closed", func(t *testing.T) {
		db, _ := startTestDatabase(t)
		e := testRouter(db)
		question := postQuestion(t, e, alice, `{"title":"質問","body":"本文","category":"programming"}`)
		path := fmt.Sprintf("/api/questions/%d", question.ID)

		detail := decodeResponse[handler.QuestionDetail](t, apiRequest(t, e, http.MethodGet, path, bob, "", http.StatusOK))
		if detail.Permissions.IsAuthor || detail.Permissions.CanClose {
			t.Fatalf("other member permissions = %+v", detail.Permissions)
		}
		apiRequest(t, e, http.MethodPost, path+"/close", bob, "", http.StatusForbidden)
		apiRequest(t, e, http.MethodPost, path+"/close", alice, "", http.StatusOK)
		apiRequest(t, e, http.MethodPost, path+"/close", bob, "", http.StatusForbidden)
	})

	t.Run("question does not exist", func(t *testing.T) {
		db, _ := startTestDatabase(t)
		e := testRouter(db)
		apiRequest(t, e, http.MethodPost, "/api/questions/2147483647/close", alice, "", http.StatusNotFound)
	})
}
