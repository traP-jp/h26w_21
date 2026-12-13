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

	"github.com/cp-20/web-mini-template/server/internal/handler"
	"github.com/cp-20/web-mini-template/server/internal/middleware/authx"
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

	e := echo.New()
	e.HideBanner = true
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(authx.New(authx.ParseMode(getenv("AUTH_MODE", string(authx.ModeSoft)))))

	members, err := handler.ParseTraqIDs("QA_DEV_USERS", os.Getenv("QA_DEV_USERS"))
	if err != nil {
		log.Fatal(err)
	}
	admins, err := handler.ParseTraqIDs("QA_ADMIN_USERS", os.Getenv("QA_ADMIN_USERS"))
	if err != nil {
		log.Fatal(err)
	}
	h := handler.New(db, members, admins)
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
