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
		question.CreatedAt != question.LastActivityAt || question.ClosedAt != nil || question.AnswerCount != 0 ||
		question.Tags == nil || len(question.Tags) != 0 || question.Body != "# Markdown\n" {
		t.Fatalf("created question = %+v", question)
	}
	path := fmt.Sprintf("/api/questions/%d", question.ID)
	apiRequest(t, e, http.MethodPatch, path, bob, `{"title":"他人の編集"}`, http.StatusForbidden)
	closed := decodeResponse[handler.ClosedQuestion](t, apiRequest(t, e, http.MethodPost, path+"/close", alice, "", http.StatusOK))
	if closed.UpdatedAt <= question.UpdatedAt || closed.LastActivityAt != question.LastActivityAt ||
		closed.ClosedAt == nil || *closed.ClosedAt != closed.UpdatedAt {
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
		detail.ClosedAt == nil || *detail.ClosedAt != *closed.ClosedAt ||
		detail.Answers == nil || len(detail.Answers) != 0 {
		t.Fatalf("persisted question = %+v", detail)
	}
	// 同じ内容の再送では updatedAt / lastActivityAt / closedAt を維持する。
	repeated := decodeResponse[handler.Question](t, apiRequest(t, restarted, http.MethodPatch, path, alice, `{"title":"訂正","body":"  更新\n","category":"programming"}`, http.StatusOK))
	if repeated.UpdatedAt != detail.UpdatedAt || repeated.LastActivityAt != detail.LastActivityAt ||
		repeated.ClosedAt == nil || *repeated.ClosedAt != *detail.ClosedAt {
		t.Fatalf("repeated patch changed timestamps: %+v vs %+v", repeated, detail.Question)
	}
}

func TestQuestionCloseWithMySQL(t *testing.T) {
	t.Run("author can close and repeated close keeps timestamps", func(t *testing.T) {
		db, _ := startTestDatabase(t)
		e := testRouter(db)
		createdResp := apiRequest(t, e, http.MethodPost, "/api/questions", alice, `{"title":"質問","body":"本文","category":"programming"}`, http.StatusCreated)
		createdRaw := decodeResponse[map[string]json.RawMessage](t, createdResp)
		if raw, ok := createdRaw["closedAt"]; !ok || string(raw) != "null" {
			t.Fatalf("created closedAt json = (%q, %v), want null", string(raw), ok)
		}
		question := decodeResponse[handler.Question](t, createdResp)
		path := fmt.Sprintf("/api/questions/%d", question.ID)

		detailResp := apiRequest(t, e, http.MethodGet, path, alice, "", http.StatusOK)
		detailRaw := decodeResponse[map[string]json.RawMessage](t, detailResp)
		if raw, ok := detailRaw["closedAt"]; !ok || string(raw) != "null" {
			t.Fatalf("open detail closedAt json = (%q, %v), want null", string(raw), ok)
		}
		detail := decodeResponse[handler.QuestionDetail](t, detailResp)
		if !detail.Permissions.IsAuthor || !detail.Permissions.CanClose || detail.ClosedAt != nil {
			t.Fatalf("author state before closing = %+v", detail)
		}

		closed := decodeResponse[handler.ClosedQuestion](t, apiRequest(t, e, http.MethodPost, path+"/close", alice, "", http.StatusOK))
		wantPerm := handler.QuestionPermissions{IsAuthor: true, CanClose: false}
		if closed.Status != "closed" || closed.UpdatedAt <= question.UpdatedAt ||
			closed.LastActivityAt != question.LastActivityAt || closed.ClosedAt == nil ||
			*closed.ClosedAt != closed.UpdatedAt || closed.Permissions != wantPerm {
			t.Fatalf("closed question = %+v", closed)
		}
		closedAgain := decodeResponse[handler.ClosedQuestion](t, apiRequest(t, e, http.MethodPost, path+"/close", alice, "", http.StatusOK))
		if closedAgain.Question.UpdatedAt != closed.Question.UpdatedAt ||
			closedAgain.Question.LastActivityAt != closed.Question.LastActivityAt ||
			closedAgain.Question.ClosedAt == nil || *closedAgain.Question.ClosedAt != *closed.Question.ClosedAt ||
			closedAgain.Permissions != wantPerm {
			t.Fatalf("repeated close = %+v, want %+v", closedAgain, closed)
		}

		// クローズ後にタグ更新や回答投稿をしても closedAt は維持される。
		tagged := decodeResponse[handler.Question](t, apiRequest(t, e, http.MethodPut, path+"/tags", alice, `{"tags":["Go"]}`, http.StatusOK))
		if tagged.ClosedAt == nil || *tagged.ClosedAt != *closed.ClosedAt {
			t.Fatalf("closedAt changed after tag update: %+v vs %+v", tagged.ClosedAt, closed.ClosedAt)
		}
		apiRequest(t, e, http.MethodPost, path+"/answers", bob, `{"body":"補足回答"}`, http.StatusCreated)

		detail = decodeResponse[handler.QuestionDetail](t, apiRequest(t, e, http.MethodGet, path, alice, "", http.StatusOK))
		if detail.Question.Status != "closed" || detail.ClosedAt == nil || *detail.ClosedAt != *closed.ClosedAt || detail.Permissions != wantPerm {
			t.Fatalf("question detail after close = %+v, want closedAt=%v", detail, *closed.ClosedAt)
		}
		list := decodeResponse[handler.QuestionPage](t, apiRequest(t, e, http.MethodGet, "/api/questions", alice, "", http.StatusOK))
		if len(list.Items) != 1 || list.Items[0].ClosedAt == nil || *list.Items[0].ClosedAt != *closed.ClosedAt {
			t.Fatalf("question list after close = %+v, want closedAt=%v", list.Items, *closed.ClosedAt)
		}
		interests := decodeResponse[handler.InterestedQuestionPage](t, apiRequest(t, e, http.MethodGet, "/api/me/interests", alice, "", http.StatusOK))
		if len(interests.Items) != 1 || interests.Items[0].ClosedAt == nil || *interests.Items[0].ClosedAt != *closed.ClosedAt {
			t.Fatalf("my interests after close = %+v, want closedAt=%v", interests.Items, *closed.ClosedAt)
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
