package handler_test

import (
	"net/http"
	"strings"
	"testing"
)

func TestAPIRequiresMember(t *testing.T) {
	t.Parallel()
	e := testRouter(nil)
	for _, id := range []string{"", "not a traQ ID", strings.Repeat("a", 33)} {
		apiRequest(t, e, http.MethodGet, "/api/questions", id, "", http.StatusUnauthorized)
	}
	for _, method := range []string{http.MethodPost, http.MethodDelete} {
		apiRequest(t, e, method, "/api/questions/1/interest", "", "", http.StatusUnauthorized)
	}
	apiRequest(t, e, http.MethodGet, "/api/questions/1/interested-members", "", "", http.StatusUnauthorized)
}
