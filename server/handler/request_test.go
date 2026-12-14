package handler_test

import (
	"net/http"
	"strings"
	"testing"
)

func TestQuestionRequestValidation(t *testing.T) {
	t.Parallel()
	e := testRouter(nil)
	for _, query := range []string{
		"page=", "page=0", "page=abc", "page=1&page=2",
		"pageSize=", "pageSize=0", "pageSize=101", "pageSize=10&pageSize=20",
		"sort=", "sort=newset", "sort=updated", "sort=answers", "sort=newest&sort=interest",
	} {
		apiRequest(t, e, http.MethodGet, "/api/questions?"+query, alice, "", http.StatusBadRequest)
	}
	for _, id := range []string{"2147483648", "0", "abc"} {
		apiRequest(t, e, http.MethodGet, "/api/questions/"+id, alice, "", http.StatusBadRequest)
	}
	for _, body := range []string{
		`{"title":"\u3000","body":"text","category":"日常"}`, `{"title":"質問","category":"日常"}`,
		`{"title":"質問","body":"text","category":"日常","extra":1}`,
		`{"title":"` + strings.Repeat("あ", 121) + `","body":"text","category":"日常"}`,
	} {
		apiRequest(t, e, http.MethodPost, "/api/questions", alice, body, http.StatusBadRequest)
	}
	for _, body := range []string{
		``, `{}`, `null`, `[]`, `{"body":null}`, `{"title":"訂正","body":null}`, `{"status":"closed"}`, `{"title":123}`, `{"title":"a"} {}`,
	} {
		apiRequest(t, e, http.MethodPatch, "/api/questions/1", alice, body, http.StatusBadRequest)
	}
	tooLargeBody := `{"title":"質問","body":"` + strings.Repeat("a", 1<<20) + `","category":"日常"}`
	apiRequest(t, e, http.MethodPost, "/api/questions", alice, tooLargeBody, http.StatusRequestEntityTooLarge)
}

func TestQuestionStatusRequests(t *testing.T) {
	t.Parallel()
	e := testRouter(nil)
	const path = "/api/questions/1/status"
	apiRequest(t, e, http.MethodPatch, "/api/questions/0/status", admin, `{"status":"closed"}`, http.StatusBadRequest)
	apiRequest(t, e, http.MethodPatch, path, "", `{"status":"closed"}`, http.StatusUnauthorized)
	for _, body := range []string{"", `{}`, `{"status":null}`, `{"status":"invalid"}`} {
		apiRequest(t, e, http.MethodPatch, path, admin, body, http.StatusBadRequest)
	}
}

func TestAnswerRequestValidation(t *testing.T) {
	t.Parallel()
	e := testRouter(nil)
	apiRequest(t, e, http.MethodPost, "/api/questions/1/answers", alice, `{"body":" "}`, http.StatusBadRequest)
	apiRequest(t, e, http.MethodPatch, "/api/answers/0", alice, `{"body":"回答"}`, http.StatusBadRequest)
}

func TestProfileRequestValidation(t *testing.T) {
	t.Parallel()
	apiRequest(t, testRouter(nil), http.MethodPatch, "/api/me", alice, `{"displayName":" \t"}`, http.StatusBadRequest)
}

func TestQuestionInterestRequestValidation(t *testing.T) {
	t.Parallel()
	e := testRouter(nil)
	for _, method := range []string{http.MethodPost, http.MethodDelete} {
		apiRequest(t, e, method, "/api/questions/0/interest", alice, "", http.StatusBadRequest)
	}
	apiRequest(t, e, http.MethodGet, "/api/questions/0/interested-members", alice, "", http.StatusBadRequest)
}
