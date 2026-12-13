package main

import (
	"log"
	"os"
	"path/filepath"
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
		indexPath := filepath.Join(assetsDir, "index.html")
		e.Static("/", assetsDir)
		e.File("/*", indexPath)
		log.Printf("serving assets from %s", assetsDir)
	}

	addr := getenv("API_ADDR", ":8080")
	log.Printf("api listening on %s", addr)
	if err := e.Start(addr); err != nil {
		log.Fatalf("server exited: %v", err)
	}
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
