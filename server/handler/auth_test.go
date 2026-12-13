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
}
