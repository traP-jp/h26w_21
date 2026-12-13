package handler_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"sync"
	"testing"

	"github.com/jmoiron/sqlx"
	"github.com/labstack/echo/v4"

	"github.com/traP-jp/h26w_21/server/handler"
	"github.com/traP-jp/h26w_21/server/schema"
	"github.com/traP-jp/h26w_21/server/testutil"
)

const (
	alice = "mock-alice"
	bob   = "mock-bob"
	admin = "mock-admin"
)

var sharedMySQLDSN func() (string, error)

func TestMain(m *testing.M) {
	var stopMySQL func() error
	// DB が必要な最初のテストで起動し、パッケージ全体で共有する。
	sharedMySQLDSN = sync.OnceValues(func() (string, error) {
		dsn, stop, err := testutil.StartMySQLContainer(context.Background())
		stopMySQL = stop
		return dsn, err
	})
	status := m.Run()
	if stopMySQL != nil {
		if err := stopMySQL(); err != nil {
			fmt.Fprintf(os.Stderr, "stop shared mysql container: %v\n", err)
			status = 1
		}
	}
	os.Exit(status)
}

// startTestDatabase は直列に実行する結合テストごとに、共有 DB のスキーマを作り直す。
func startTestDatabase(t *testing.T) (*sqlx.DB, string) {
	t.Helper()
	if testing.Short() {
		t.Skip("requires a MySQL container")
	}
	dsn, err := sharedMySQLDSN()
	if err != nil {
		t.Fatal(err)
	}
	db := connectTestDatabase(t, dsn)
	testutil.ResetTables(t, db)
	if err := schema.Apply(dsn); err != nil {
		t.Fatalf("apply schema: %v", err)
	}
	return db, dsn
}

func connectTestDatabase(t *testing.T, dsn string) *sqlx.DB {
	t.Helper()
	db := testutil.ConnectDB(t, dsn)
	t.Cleanup(func() { _ = db.Close() })
	return db
}

func testRouter(db *sqlx.DB) *echo.Echo {
	e := echo.New()
	h := handler.New(db, map[string]bool{admin: true})
	e.Use(h.RequireMember)
	h.RegisterRoutes(e)
	// 本番と同じく、画面配信用のフォールバックも登録する。
	e.GET("/*", func(c echo.Context) error { return c.String(http.StatusOK, "index.html") })
	return e
}

func apiRequest(t *testing.T, e *echo.Echo, method, path, member, body string, status int) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if body != "" {
		req.Header.Set(echo.HeaderContentType, echo.MIMEApplicationJSON)
	}
	if member != "" {
		req.Header.Set(handler.HeaderForwardedUser, member)
	}
	res := httptest.NewRecorder()
	e.ServeHTTP(res, req)
	if res.Code != status {
		t.Fatalf("%s %s as %s returned %d, want %d: %s", method, path, member, res.Code, status, res.Body)
	}
	if method == http.MethodGet && status == http.StatusOK && strings.HasPrefix(path, "/api/") {
		if got := res.Header().Get(echo.HeaderCacheControl); got != "private, no-store" {
			t.Fatalf("%s %s returned Cache-Control %q, want private, no-store", method, path, got)
		}
	}
	if status >= 400 {
		err := decodeResponse[struct {
			Message string `json:"message"`
		}](t, res)
		if err.Message == "" {
			t.Fatalf("%s %s returned an empty error message", method, path)
		}
	}
	return res
}

func decodeResponse[T any](t *testing.T, res *httptest.ResponseRecorder) T {
	t.Helper()
	var value T
	if err := json.Unmarshal(res.Body.Bytes(), &value); err != nil {
		t.Fatalf("decode response: %v", err)
	}
	return value
}

func postQuestion(t *testing.T, e *echo.Echo, member, body string) handler.Question {
	t.Helper()
	return decodeResponse[handler.Question](t, apiRequest(t, e, http.MethodPost, "/api/questions", member, body, http.StatusCreated))
}
