package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/labstack/echo/v4"

	"github.com/traP-jp/h26w_21/server/handler"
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

func TestParseEmbedder(t *testing.T) {
	tests := []struct {
		name     string
		provider string
		baseURL  string
		apiKey   string
		wantNil  bool
		wantErr  bool
		wantType string
	}{
		{
			name:     "unset defaults to http with base URL",
			provider: "",
			baseURL:  "https://embed.example.com",
			apiKey:   "secret",
			wantType: "*handler.HTTPEmbedder",
		},
		{
			name:     "explicit http with base URL",
			provider: " HTTP ",
			baseURL:  "http://127.0.0.1:8000",
			wantType: "*handler.HTTPEmbedder",
		},
		{
			name:     "unset without base URL fails",
			provider: "",
			baseURL:  "",
			wantErr:  true,
		},
		{
			name:     "explicit http without base URL fails",
			provider: "http",
			baseURL:  "",
			wantErr:  true,
		},
		{
			name:     "invalid base URL fails",
			provider: "",
			baseURL:  "https://embed.example.com?foo=bar",
			wantErr:  true,
		},
		{
			name:     "fake provider without base URL",
			provider: "fake",
			wantType: "*handler.FakeEmbedder",
		},
		{
			name:     "disabled provider returns nil",
			provider: "disabled",
			wantNil:  true,
		},
		{
			name:     "unknown provider fails",
			provider: "unknown",
			baseURL:  "https://embed.example.com",
			wantErr:  true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			embedder, _, err := parseEmbedder(tt.provider, tt.baseURL, tt.apiKey)
			if tt.wantErr {
				if err == nil {
					t.Fatalf("expected error, got nil (embedder=%T)", embedder)
				}
				return
			}
			if err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
			if tt.wantNil {
				if embedder != nil {
					t.Fatalf("expected nil embedder, got %T", embedder)
				}
				return
			}
			if embedder == nil {
				t.Fatalf("expected %s, got nil", tt.wantType)
			}
			switch tt.wantType {
			case "*handler.HTTPEmbedder":
				if _, ok := embedder.(*handler.HTTPEmbedder); !ok {
					t.Fatalf("expected *handler.HTTPEmbedder, got %T", embedder)
				}
			case "*handler.FakeEmbedder":
				if _, ok := embedder.(*handler.FakeEmbedder); !ok {
					t.Fatalf("expected *handler.FakeEmbedder, got %T", embedder)
				}
			}
		})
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
