package handler_test

import (
	"fmt"
	"net/http"
	"testing"

	"github.com/traP-jp/h26w_21/server/handler"
)

func TestAnswersWithMySQL(t *testing.T) {
	db, dsn := startTestDatabase(t)
	e := testRouter(db)
	apiRequest(t, e, http.MethodPatch, "/api/answers/2147483647", alice, `{"body":"text"}`, http.StatusNotFound)
	apiRequest(t, e, http.MethodPost, "/api/questions/2147483647/answers", alice, `{"body":"text"}`, http.StatusNotFound)

	question := postQuestion(t, e, alice, `{"title":"質問","body":"本文","category":"日常"}`)
	questionPath := fmt.Sprintf("/api/questions/%d", question.ID)
	apiRequest(t, e, http.MethodPatch, questionPath+"/status", alice, `{"status":"closed"}`, http.StatusOK)
	answersPath := questionPath + "/answers"
	first := decodeResponse[handler.Answer](t, apiRequest(t, e, http.MethodPost, answersPath, alice, `{"body":"自己回答"}`, http.StatusCreated))
	second := decodeResponse[handler.Answer](t, apiRequest(t, e, http.MethodPost, answersPath, alice, `{"body":"追記"}`, http.StatusCreated))
	answerPath := fmt.Sprintf("/api/answers/%d", first.ID)
	apiRequest(t, e, http.MethodPatch, answerPath, bob, `{"body":"他人の編集"}`, http.StatusForbidden)
	answer := decodeResponse[handler.Answer](t, apiRequest(t, e, http.MethodPatch, answerPath, alice, `{"body":"訂正済み"}`, http.StatusOK))
	if answer.QuestionID != question.ID || answer.Body != "訂正済み" || answer.UpdatedAt == first.UpdatedAt {
		t.Fatalf("updated answer = %+v", answer)
	}

	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	restarted := testRouter(connectTestDatabase(t, dsn))
	detail := decodeResponse[handler.QuestionDetail](t, apiRequest(t, restarted, http.MethodGet, questionPath, alice, "", http.StatusOK))
	if len(detail.Answers) != 2 || detail.Answers[0].ID != first.ID || detail.Answers[1].ID != second.ID ||
		detail.Answers[0].Body != answer.Body || !detail.Answers[0].Permissions.CanEdit {
		t.Fatalf("persisted answers = %+v", detail.Answers)
	}
}
