package handler_test

import (
	"net/http"
	"testing"
)

func TestUnknownAPIRouteReturnsNotFound(t *testing.T) {
	t.Parallel()
	apiRequest(t, testRouter(nil), http.MethodGet, "/api/unknown", alice, "", http.StatusNotFound)
}
