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

	question := postQuestion(t, e, alice, `{"title":"質問","body":"本文","category":"programming"}`)
	questionPath := fmt.Sprintf("/api/questions/%d", question.ID)
	closed := decodeResponse[handler.ClosedQuestion](t, apiRequest(t, e, http.MethodPost, questionPath+"/close", alice, "", http.StatusOK))
	answersPath := questionPath + "/answers"
	first := decodeResponse[handler.Answer](t, apiRequest(t, e, http.MethodPost, answersPath, alice, `{"body":"自己回答"}`, http.StatusCreated))
	if first.Reactions.Hearted || first.Reactions.Stamps == nil || len(first.Reactions.Stamps) != 0 {
		t.Fatalf("initial answer reactions = %+v", first.Reactions)
	}
	second := decodeResponse[handler.Answer](t, apiRequest(t, e, http.MethodPost, answersPath, bob, `{"body":"他者回答"}`, http.StatusCreated))
	afterCreate := decodeResponse[handler.QuestionDetail](t, apiRequest(t, e, http.MethodGet, questionPath, alice, "", http.StatusOK))
	if afterCreate.AnswerCount != 2 || afterCreate.UpdatedAt != closed.UpdatedAt || afterCreate.LastActivityAt != second.CreatedAt {
		t.Fatalf("question after answers = %+v, second = %+v", afterCreate, second)
	}

	answerPath := fmt.Sprintf("/api/answers/%d", first.ID)
	apiRequest(t, e, http.MethodPatch, answerPath, bob, `{"body":"他人の編集"}`, http.StatusForbidden)
	// 同じ本文の再送では updatedAt も質問の lastActivityAt も変わらない。
	unchanged := decodeResponse[handler.Answer](t, apiRequest(t, e, http.MethodPatch, answerPath, alice, `{"body":"自己回答"}`, http.StatusOK))
	if unchanged.UpdatedAt != first.UpdatedAt {
		t.Fatalf("unchanged answer updatedAt changed: %+v", unchanged)
	}
	afterUnchanged := decodeResponse[handler.QuestionDetail](t, apiRequest(t, e, http.MethodGet, questionPath, alice, "", http.StatusOK))
	if afterUnchanged.LastActivityAt != afterCreate.LastActivityAt {
		t.Fatalf("unchanged answer changed lastActivityAt: %+v", afterUnchanged)
	}

	answer := decodeResponse[handler.Answer](t, apiRequest(t, e, http.MethodPatch, answerPath, alice, `{"body":"訂正済み"}`, http.StatusOK))
	if answer.QuestionID != question.ID || answer.Body != "訂正済み" || answer.UpdatedAt <= first.UpdatedAt {
		t.Fatalf("updated answer = %+v", answer)
	}

	// 同じ新本文への並行 PATCH でも最新の本文が返ること（MVCC Read View 固定による古い値返却が起きないこと）
	t.Run("concurrent patches with same new body return updated body", func(t *testing.T) {
		bodies := make(chan string, 2)
		t.Run("parallel", func(t *testing.T) {
			for i := 0; i < 2; i++ {
				t.Run(fmt.Sprintf("worker-%d", i), func(t *testing.T) {
					t.Parallel()
					res := decodeResponse[handler.Answer](t, apiRequest(t, e, http.MethodPatch, answerPath, alice, `{"body":"並行更新済み"}`, http.StatusOK))
					bodies <- res.Body
				})
			}
		})
		close(bodies)
		for b := range bodies {
			if b != "並行更新済み" {
				t.Fatalf("concurrent patch returned stale body %q, want 並行更新済み", b)
			}
		}
	})

	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	restarted := testRouter(connectTestDatabase(t, dsn))
	detail := decodeResponse[handler.QuestionDetail](t, apiRequest(t, restarted, http.MethodGet, questionPath, alice, "", http.StatusOK))
	if len(detail.Answers) != 2 || detail.Answers[0].ID != first.ID || detail.Answers[1].ID != second.ID ||
		detail.Answers[0].Body != "並行更新済み" || !detail.Answers[0].Permissions.IsAuthor || detail.Answers[1].Permissions.IsAuthor ||
		detail.UpdatedAt != closed.UpdatedAt || detail.LastActivityAt != detail.Answers[0].UpdatedAt {
		t.Fatalf("persisted answers = %+v", detail)
	}
}

func TestAnswerWhitespaceBodyWithMySQL(t *testing.T) {
	db, _ := startTestDatabase(t)
	e := testRouter(db)

	question := postQuestion(t, e, alice, `{"title":"質問","body":"本文","category":"programming"}`)
	answersPath := fmt.Sprintf("/api/questions/%d/answers", question.ID)

	apiRequest(t, e, http.MethodPost, answersPath, bob, `{"body":""}`, http.StatusBadRequest)

	const initialBody = " \u3000\n"
	created := decodeResponse[handler.Answer](t, apiRequest(t, e, http.MethodPost, answersPath, bob, `{"body":" \u3000\n"}`, http.StatusCreated))
	if created.Body != initialBody {
		t.Fatalf("created answer body = %q, want %q", created.Body, initialBody)
	}

	answerPath := fmt.Sprintf("/api/answers/%d", created.ID)
	apiRequest(t, e, http.MethodPatch, answerPath, bob, `{"body":""}`, http.StatusBadRequest)

	updated := decodeResponse[handler.Answer](t, apiRequest(t, e, http.MethodPatch, answerPath, bob, `{"body":"\t "}`, http.StatusOK))
	if updated.Body != "\t " || updated.UpdatedAt <= created.UpdatedAt {
		t.Fatalf("updated answer = %+v, created = %+v", updated, created)
	}

	detail := decodeResponse[handler.QuestionDetail](t, apiRequest(t, e, http.MethodGet, fmt.Sprintf("/api/questions/%d", question.ID), alice, "", http.StatusOK))
	if len(detail.Answers) != 1 || detail.Answers[0].Body != "\t " {
		t.Fatalf("persisted answers = %+v", detail.Answers)
	}
}
