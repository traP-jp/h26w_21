package handler_test

import (
	"net/http"
	"testing"
)

func TestUnknownAPIRouteReturnsNotFound(t *testing.T) {
	t.Parallel()
	e := testRouter(nil)
	apiRequest(t, e, http.MethodGet, "/api", alice, "", http.StatusNotFound)
	apiRequest(t, e, http.MethodGet, "/api/unknown", alice, "", http.StatusNotFound)
}
