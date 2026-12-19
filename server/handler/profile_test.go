package handler_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/traP-jp/h26w_21/server/handler"
)

func TestProfileWithMySQL(t *testing.T) {
	db, dsn := startTestDatabase(t)
	e := testRouter(db)
	profile := decodeResponse[handler.MemberProfile](t, apiRequest(t, e, http.MethodGet, "/api/me", alice, "", http.StatusOK))
	if profile != (handler.MemberProfile{TraqID: alice, DisplayName: alice}) {
		t.Fatalf("initial profile = %+v", profile)
	}

	question := postQuestion(t, e, alice, `{"title":"質問","body":"本文","category":"programming"}`)
	path := fmt.Sprintf("/api/questions/%d", question.ID)
	apiRequest(t, e, http.MethodPost, path+"/answers", alice, `{"body":"回答"}`, http.StatusCreated)
	updated := decodeResponse[handler.MemberProfile](t, apiRequest(t, e, http.MethodPatch, "/api/me", alice, `{"displayName":"更新した名前"}`, http.StatusOK))
	if updated != (handler.MemberProfile{TraqID: alice, DisplayName: "更新した名前"}) {
		t.Fatalf("updated profile = %+v", updated)
	}

	restarted := testRouter(connectTestDatabase(t, dsn))
	detail := decodeResponse[handler.QuestionDetail](t, apiRequest(t, restarted, http.MethodGet, path, bob, "", http.StatusOK))
	if detail.Author != updated || len(detail.Answers) != 1 || detail.Answers[0].Author != updated {
		t.Fatalf("display names after profile update = %+v", detail)
	}
}
