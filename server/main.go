package main

import (
	"log"
	"os"
	"strings"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"

	"github.com/traP-jp/h26w_21/server/handler"
	"github.com/traP-jp/h26w_21/server/schema"
)

func main() {
	dsn := getenv("DB_DSN", "app:app@tcp(localhost:3306)/app?parseTime=true&multiStatements=true")
	dbConfig, err := mysql.ParseDSN(dsn)
	if err != nil {
		log.Fatalf("invalid DB_DSN: %v", err)
	}
	// DATETIME を UTC の時刻として読み書きする。
	dbConfig.ParseTime = true
	dbConfig.Loc = time.UTC
	db, err := sqlx.Connect("mysql", dbConfig.FormatDSN())
	if err != nil {
		log.Fatalf("failed to connect db: %v", err)
	}
	defer db.Close()
	// 起動のたびに、DB を schema/schema.sql の形に合わせる。すでに同じ形なら何もしない。
	if err := schema.Apply(dbConfig.FormatDSN()); err != nil {
		log.Fatalf("failed to apply db schema: %v", err)
	}

	e := echo.New()
	e.HideBanner = true
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	admins, err := handler.ParseTraqIDs("QA_ADMIN_USERS", os.Getenv("QA_ADMIN_USERS"))
	if err != nil {
		log.Fatal(err)
	}
	h := handler.New(db, admins)
	// 画面のファイルも含め、すべてのリクエストでログイン済みの部員を要求する。
	e.Use(h.RequireMember)
	h.RegisterRoutes(e)

	assetsDir := getenv("ASSETS_DIR", "")
	if assetsDir != "" {
		e.Use(assetsMiddleware(assetsDir))
		log.Printf("serving assets from %s", assetsDir)
	}

	addr := getenv("API_ADDR", ":8080")
	log.Printf("api listening on %s", addr)
	if err := e.Start(addr); err != nil {
		log.Fatalf("server exited: %v", err)
	}
}

// assetsMiddleware は、ビルド済みの画面を dir から配信するミドルウェアを返す。
// /api 以下には何もしない。それ以外では、dir にファイルがあればそれを返し、
// 無ければ index.html を返す（SPA のため）。ただし /assets/ 以下で無いものは 404 にする。
// デプロイ前のビルドの JS を古いタブが読みに来たとき、HTML を返して原因をわかりにくくしないため。
func assetsMiddleware(dir string) echo.MiddlewareFunc {

	// パスが /api/ 以下または /assets/ 以下のどちらでもない場合は SPA ルーティング
	spa := middleware.StaticWithConfig(middleware.StaticConfig{
		Root:  dir,
		HTML5: true,
		Skipper: func(c echo.Context) bool {
			return strings.HasPrefix(c.Request().URL.Path, "/api/") ||
				strings.HasPrefix(c.Request().URL.Path, "/assets/")
		},
	})

	// パスが /assets/ 以下の場合は静的ファイルを返し、なければ 404
	files := middleware.StaticWithConfig(middleware.StaticConfig{
		Root: dir,
		Skipper: func(c echo.Context) bool {
			return !strings.HasPrefix(c.Request().URL.Path, "/assets/")
		},
	})

	// このミドルウェアでは /api/ 以下を処理しない
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return files(spa(next))
	}
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
