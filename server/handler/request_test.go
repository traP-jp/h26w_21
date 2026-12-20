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
		"page=", "page=0", "page=abc", "page=1&page=2", "page=%ZZ", "author=%ZZ",
		"fullText=%FF", "tag=%FF",
		"pageSize=", "pageSize=0", "pageSize=101", "pageSize=10&pageSize=20",
		"sort=", "sort=newset", "sort=newest&sort=interest",
	} {
		apiRequest(t, e, http.MethodGet, "/api/questions?"+query, alice, "", http.StatusBadRequest)
	}
	for _, id := range []string{"2147483648", "0", "abc"} {
		apiRequest(t, e, http.MethodGet, "/api/questions/"+id, alice, "", http.StatusBadRequest)
	}
	for _, body := range []string{
		`{"title":"\u3000","body":"text","category":"programming"}`, `{"title":"質問","category":"programming"}`,
		`{"title":"質問","body":"","category":"programming"}`,
		`{"title":"質問","body":"` + strings.Repeat("あ", 20001) + `","category":"programming"}`,
		`{"title":"質問","body":"text","category":"programming","extra":1}`,
		`{"TITLE":"質問","body":"text","category":"programming"}`,
		`{"title":"` + strings.Repeat("あ", 121) + `","body":"text","category":"programming"}`,
	} {
		apiRequest(t, e, http.MethodPost, "/api/questions", alice, body, http.StatusBadRequest)
	}
	for _, body := range []string{
		``, `{}`, `null`, `[]`, `{"body":null}`, `{"body":""}`, `{"title":"\u3000"}`, `{"title":"訂正","body":null}`, `{"status":"closed"}`, `{"title":123}`, `{"Title":"a"}`, `{"title":"a","TITLE":"b"}`, `{"title":"a"} {}`,
	} {
		apiRequest(t, e, http.MethodPatch, "/api/questions/1", alice, body, http.StatusBadRequest)
	}
	tooLargeBody := `{"title":"質問","body":"` + strings.Repeat("a", 1<<20) + `","category":"programming"}`
	apiRequest(t, e, http.MethodPost, "/api/questions", alice, tooLargeBody, http.StatusRequestEntityTooLarge)
}

func TestQuestionCloseRequests(t *testing.T) {
	t.Parallel()
	e := testRouter(nil)
	apiRequest(t, e, http.MethodPost, "/api/questions/0/close", alice, "", http.StatusBadRequest)
	apiRequest(t, e, http.MethodPost, "/api/questions/1/close", "", "", http.StatusUnauthorized)
	// 廃止された旧ルートは 404 になる。
	apiRequest(t, e, http.MethodPatch, "/api/questions/1/status", alice, `{"status":"closed"}`, http.StatusNotFound)
}

func TestAnswerRequestValidation(t *testing.T) {
	t.Parallel()
	e := testRouter(nil)
	apiRequest(t, e, http.MethodPost, "/api/questions/1/answers", alice, `{"body":""}`, http.StatusBadRequest)
	apiRequest(t, e, http.MethodPost, "/api/questions/1/answers", alice, `{"body":"`+strings.Repeat("あ", 20001)+`"}`, http.StatusBadRequest)
	apiRequest(t, e, http.MethodPost, "/api/questions/1/answers", alice, `{"BODY":"回答"}`, http.StatusBadRequest)
	apiRequest(t, e, http.MethodPatch, "/api/answers/1", alice, `{"body":""}`, http.StatusBadRequest)
	apiRequest(t, e, http.MethodPatch, "/api/answers/0", alice, `{"body":"回答"}`, http.StatusBadRequest)
}

func TestProfileRequestValidation(t *testing.T) {
	t.Parallel()
	e := testRouter(nil)
	apiRequest(t, e, http.MethodGet, "/api/me", "", "", http.StatusUnauthorized)
	apiRequest(t, e, http.MethodPatch, "/api/me", "", `{"bio":"hi"}`, http.StatusUnauthorized)
	apiRequest(t, e, http.MethodGet, "/api/members/"+alice, "", "", http.StatusUnauthorized)

	for _, body := range []string{
		``, `{}`, `null`, `[]`,
		`{"displayName":null}`, `{"bio":null}`, `{"displayName":"Alice","bio":null}`,
		`{"displayName":""}`, `{"displayName":" \t"}`,
		`{"displayName":"` + strings.Repeat("あ", 33) + `"}`,
		`{"bio":"` + strings.Repeat("あ", 1001) + `"}`,
		`{"bio":123}`, `{"DISPLAYNAME":"Alice"}`, `{"BIO":"hi"}`, `{"extra":"x"}`,
	} {
		apiRequest(t, e, http.MethodPatch, "/api/me", alice, body, http.StatusBadRequest)
	}
	for _, traqID := range []string{"@alice", strings.Repeat("a", 33), "alice!", "alice.bob"} {
		apiRequest(t, e, http.MethodGet, "/api/members/"+traqID, alice, "", http.StatusBadRequest)
	}
}

func TestQuestionInterestRequestValidation(t *testing.T) {
	t.Parallel()
	e := testRouter(nil)
	for _, method := range []string{http.MethodPost, http.MethodDelete} {
		apiRequest(t, e, method, "/api/questions/0/interest", alice, "", http.StatusBadRequest)
	}
	// 廃止された旧ルートは 404 になる。
	apiRequest(t, e, http.MethodGet, "/api/questions/1/interested-members", alice, "", http.StatusNotFound)
}
