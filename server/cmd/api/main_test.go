package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/labstack/echo/v4"
)

func TestStaticAssetsAndSPAFallback(t *testing.T) {
	assetsDir := t.TempDir()
	if err := os.Mkdir(filepath.Join(assetsDir, "assets"), 0o755); err != nil {
		t.Fatal(err)
	}
	const index = "<!doctype html><title>Test app</title>"
	const css = "body { color: blue; }"
	for name, content := range map[string]string{"index.html": index, "assets/app.css": css} {
		if err := os.WriteFile(filepath.Join(assetsDir, name), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}

	e := echo.New()
	e.GET("/api/members", func(c echo.Context) error {
		return c.JSONBlob(http.StatusOK, []byte(`{"data":[]}`))
	})
	registerAssets(e, assetsDir)

	for _, tc := range []struct {
		path        string
		body        string
		contentType string
	}{
		{path: "/", body: index, contentType: "text/html"},
		{path: "/members", body: index, contentType: "text/html"},
		{path: "/assets/app.css", body: css, contentType: "text/css"},
		{path: "/api/members", body: `{"data":[]}`, contentType: "application/json"},
	} {
		t.Run(tc.path, func(t *testing.T) {
			response := httptest.NewRecorder()
			e.ServeHTTP(response, httptest.NewRequest(http.MethodGet, tc.path, nil))

			if response.Code != http.StatusOK || response.Body.String() != tc.body {
				t.Fatalf("got HTTP %d with body %q, want HTTP 200 with body %q", response.Code, response.Body.String(), tc.body)
			}
			if contentType := response.Header().Get("Content-Type"); !strings.HasPrefix(contentType, tc.contentType) {
				t.Errorf("got content type %q, want %q", contentType, tc.contentType)
			}
		})
	}
}
