package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/labstack/echo/v4"
)

func TestAssetsMiddleware(t *testing.T) {
	dir := t.TempDir()
	writeFile(t, filepath.Join(dir, "index.html"), "INDEX")
	writeFile(t, filepath.Join(dir, "assets", "app.js"), "JS")
	writeFile(t, filepath.Join(dir, "favicon.svg"), "SVG")

	e := echo.New()
	e.Use(assetsMiddleware(dir))
	api := e.Group("/api")
	api.GET("/questions/:id", func(c echo.Context) error {
		return echo.NewHTTPError(http.StatusNotFound, "Question not found")
	})
	api.Any("/*", func(c echo.Context) error { return echo.ErrNotFound })

	tests := []struct {
		path   string
		status int
		body   string
	}{
		{"/assets/app.js", http.StatusOK, "JS"},
		{"/favicon.svg", http.StatusOK, "SVG"},
		{"/", http.StatusOK, "INDEX"},
		{"/questions/1", http.StatusOK, "INDEX"},
		// 無い /assets/ のファイルは index.html に置き換わらない。
		{"/assets/wont-exist.js", http.StatusNotFound, ""},
		// API の 404 は index.html に置き換わらない。
		{"/api", http.StatusNotFound, ""},
		{"/api/questions/999", http.StatusNotFound, ""},
		{"/api/unknown", http.StatusNotFound, ""},
	}
	for _, tt := range tests {
		res := httptest.NewRecorder()
		e.ServeHTTP(res, httptest.NewRequest(http.MethodGet, tt.path, nil))
		if res.Code != tt.status {
			t.Errorf("GET %s returned %d, want %d: %s", tt.path, res.Code, tt.status, res.Body)
			continue
		}
		if tt.body != "" && res.Body.String() != tt.body {
			t.Errorf("GET %s returned body %q, want %q", tt.path, res.Body.String(), tt.body)
		}
	}
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o644); err != nil {
		t.Fatal(err)
	}
}
