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

func TestRegisterAssets(t *testing.T) {
	t.Parallel()

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "index.html"), []byte("<html>spa</html>"), 0o600); err != nil {
		t.Fatal(err)
	}
	assetsSubdir := filepath.Join(dir, "assets")
	if err := os.MkdirAll(assetsSubdir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(assetsSubdir, "app.js"), []byte("console.log('ok');"), 0o600); err != nil {
		t.Fatal(err)
	}

	e := echo.New()
	h := handler.New(nil)
	e.Use(h.RequireMember)
	h.RegisterRoutes(e)
	registerAssets(e, dir)

	t.Run("静的アセットファイルを index.html で上書きせず配信できる", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/assets/app.js", nil)
		req.Header.Set(handler.HeaderForwardedUser, "alice")
		res := httptest.NewRecorder()
		e.ServeHTTP(res, req)
		if res.Code != http.StatusOK {
			t.Fatalf("GET /assets/app.js = %d, want 200", res.Code)
		}
		if res.Body.String() != "console.log('ok');" {
			t.Fatalf("GET /assets/app.js body = %q, want js content", res.Body.String())
		}
	})

	t.Run("SPA ルートは index.html にフォールバックする", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/questions/123", nil)
		req.Header.Set(handler.HeaderForwardedUser, "alice")
		res := httptest.NewRecorder()
		e.ServeHTTP(res, req)
		if res.Code != http.StatusOK {
			t.Fatalf("GET /questions/123 = %d, want 200", res.Code)
		}
		if res.Body.String() != "<html>spa</html>" {
			t.Fatalf("GET /questions/123 body = %q, want index.html", res.Body.String())
		}
	})

	t.Run("/api および未定義の /api/... は index.html ではなく 404 を返す", func(t *testing.T) {
		for _, path := range []string{"/api", "/api/unknown"} {
			req := httptest.NewRequest(http.MethodGet, path, nil)
			req.Header.Set(handler.HeaderForwardedUser, "alice")
			res := httptest.NewRecorder()
			e.ServeHTTP(res, req)
			if res.Code != http.StatusNotFound {
				t.Fatalf("GET %s = %d, want 404 (body=%q)", path, res.Code, res.Body.String())
			}
		}
	})

	t.Run("未認証リクエストは静的アセットでも 401 を返す", func(t *testing.T) {
		req := httptest.NewRequest(http.MethodGet, "/assets/app.js", nil)
		res := httptest.NewRecorder()
		e.ServeHTTP(res, req)
		if res.Code != http.StatusUnauthorized {
			t.Fatalf("unauthenticated GET /assets/app.js = %d, want 401", res.Code)
		}
	})
}
