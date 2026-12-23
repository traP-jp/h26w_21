package main

import (
	"context"
	"fmt"
	"log"
	"math"
	"net/url"
	"os"
	"strconv"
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
	dbConfig := buildDBConfig()
	db, err := sqlx.Connect("mysql", dbConfig.FormatDSN())
	if err != nil {
		log.Fatalf("failed to connect db: %v", err)
	}
	defer db.Close()
	// 起動のたびに、DB を schema/schema.sql の形に合わせる。すでに同じ形なら何もしない。
	if err := schema.Apply(dbConfig.FormatDSN()); err != nil {
		log.Fatalf("failed to apply db schema: %v", err)
	}

	workerCtx, cancelWorker := context.WithCancel(context.Background())
	defer cancelWorker()

	vectorIndex := buildVectorIndex(workerCtx, db)
	stampStore, cleanupStampStore := buildStampStore()
	defer cleanupStampStore()
	fileStorage := buildFileStorage()
	e := echo.New()
	e.HideBanner = true
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())

	h := handler.NewWithVectorIndex(db, vectorIndex).WithStampStore(stampStore).WithFileStorage(fileStorage)
	if notifier, appBaseURL := buildNotifier(); notifier != nil {
		h = h.WithNotifier(notifier, appBaseURL)
	}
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

	// パスが /api・/api/ 以下または /assets/ 以下のどちらでもない場合は SPA ルーティング
	spa := middleware.StaticWithConfig(middleware.StaticConfig{
		Root:  dir,
		HTML5: true,
		Skipper: func(c echo.Context) bool {
			p := c.Request().URL.Path
			return p == "/api" ||
				strings.HasPrefix(p, "/api/") ||
				strings.HasPrefix(p, "/assets/")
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

// buildDBConfig は、NeoShowcase が MariaDB の接続情報として渡す NS_MARIADB_* から
// DB の接続設定を組み立てる。未設定の項目はローカル開発用の値になる。
func buildDBConfig() *mysql.Config {
	// NewConfig は AllowNativePasswords などドライバの既定値を入れた設定を返す。
	conf := mysql.NewConfig()
	conf.User = getenv("NS_MARIADB_USER", "app")
	conf.Passwd = getenv("NS_MARIADB_PASSWORD", "app")
	conf.Net = "tcp"
	conf.Addr = getenv("NS_MARIADB_HOSTNAME", "localhost") + ":" + getenv("NS_MARIADB_PORT", "3306")
	conf.DBName = getenv("NS_MARIADB_DATABASE", "app")
	// DATETIME を UTC の時刻として読み書きする。
	conf.ParseTime = true
	conf.Loc = time.UTC
	// 起動時のスキーマ反映で、複数の文をまとめて実行する。
	conf.MultiStatements = true
	return conf
}

func buildVectorIndex(ctx context.Context, db *sqlx.DB) *handler.VectorIndex {
	minScore := handler.DefaultVectorSearchMinScore
	if raw := strings.TrimSpace(os.Getenv("VECTOR_SEARCH_MIN_SCORE")); raw != "" {
		parsed, err := strconv.ParseFloat(raw, 64)
		if err != nil || math.IsNaN(parsed) || math.IsInf(parsed, 0) || parsed < -1 || parsed > 1 {
			log.Fatalf("invalid VECTOR_SEARCH_MIN_SCORE %q: must be a number between -1 and 1", raw)
		}
		minScore = parsed
	}

	embedder, label, err := parseEmbedder(
		os.Getenv("EMBEDDING_PROVIDER"),
		os.Getenv("EMBEDDING_API_BASE_URL"),
		os.Getenv("EMBEDDING_API_KEY"),
	)
	if err != nil {
		log.Fatal(err)
	}
	if embedder == nil {
		log.Printf("vector search disabled (EMBEDDING_PROVIDER=disabled)")
	} else {
		log.Printf("vector search enabled with %s (minScore=%.2f)", label, minScore)
	}

	index := handler.NewVectorIndex(db, embedder, handler.VectorIndexConfig{MinScore: minScore})
	if index.Available() {
		if err := index.LoadFromDB(ctx); err != nil {
			log.Fatalf("failed to load vector embeddings: %v", err)
		}
		index.Start(ctx)
	}
	return index
}

func parseEmbedder(rawProvider, rawBaseURL, rawAPIKey string) (handler.Embedder, string, error) {
	provider := strings.ToLower(strings.TrimSpace(rawProvider))
	baseURL := strings.TrimSpace(rawBaseURL)
	apiKey := strings.TrimSpace(rawAPIKey)

	switch provider {
	case "", "http":
		if baseURL == "" {
			return nil, "", fmt.Errorf("EMBEDDING_API_BASE_URL is required when EMBEDDING_PROVIDER is http (or unset); set EMBEDDING_PROVIDER=fake or disabled for local development without an embedding API")
		}
		parsed, err := url.Parse(baseURL)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" || parsed.RawQuery != "" || parsed.Fragment != "" {
			return nil, "", fmt.Errorf("invalid EMBEDDING_API_BASE_URL %q: must be an http or https URL without query or fragment", baseURL)
		}
		return handler.NewHTTPEmbedder(baseURL, apiKey, nil), fmt.Sprintf("http embedder %s", parsed.Redacted()), nil
	case "fake":
		return handler.NewFakeEmbedder(0), "fake embedder", nil
	case "disabled":
		return nil, "", nil
	default:
		return nil, "", fmt.Errorf("invalid EMBEDDING_PROVIDER %q: must be http, fake, or disabled", provider)
	}
}

func buildStampStore() (*handler.StampStore, func()) {
	noop := func() {}
	provider := strings.ToLower(strings.TrimSpace(os.Getenv("TRAQ_STAMP_PROVIDER")))
	switch provider {
	case "", "traq":
		token := strings.TrimSpace(os.Getenv("TRAQ_BOT_ACCESS_TOKEN"))
		if token == "" {
			log.Fatalf("TRAQ_BOT_ACCESS_TOKEN is required when TRAQ_STAMP_PROVIDER is traq (or unset); set TRAQ_STAMP_PROVIDER=fake or disabled for local development without a token")
		}
		baseURL := strings.TrimSpace(os.Getenv("TRAQ_API_BASE_URL"))
		if baseURL == "" {
			baseURL = handler.DefaultTraQAPIBaseURL
		}
		parsed, err := url.Parse(baseURL)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" || parsed.RawQuery != "" || parsed.Fragment != "" {
			log.Fatalf("invalid TRAQ_API_BASE_URL %q: must be an http or https URL without query or fragment", baseURL)
		}
		diskCacheDir, err := os.MkdirTemp("", "chiebukuro-stamp-image-cache-*")
		cleanup := noop
		if err != nil {
			log.Printf("stamps: failed to create disk cache temp dir: %v", err)
			diskCacheDir = ""
		} else {
			cleanup = func() { _ = os.RemoveAll(diskCacheDir) }
		}
		store := handler.NewStampStore(handler.NewHTTPTraQStampFetcher(baseURL, token, nil), handler.StampStoreConfig{
			ImageDiskCacheDir: diskCacheDir,
		})
		if store.DiskCacheEnabled() {
			log.Printf("traQ stamp store enabled (%s, diskCache=%s)", parsed.Redacted(), diskCacheDir)
		} else {
			cleanup()
			cleanup = noop
			log.Printf("traQ stamp store enabled (%s, diskCache=disabled)", parsed.Redacted())
		}
		return store, cleanup
	case "fake":
		log.Printf("traQ stamp store enabled with fake provider")
		return handler.NewStampStore(handler.NewFakeStampFetcher(nil), handler.StampStoreConfig{}), noop
	case "disabled":
		log.Printf("traQ stamp store disabled (TRAQ_STAMP_PROVIDER=disabled)")
		return nil, noop
	default:
		log.Fatalf("invalid TRAQ_STAMP_PROVIDER %q: must be traq, fake, or disabled", provider)
		return nil, noop
	}
}

func buildFileStorage() handler.FileStorage {
	provider := strings.ToLower(strings.TrimSpace(os.Getenv("FILE_STORAGE_PROVIDER")))
	switch provider {
	case "", "r2":
		endpoint := strings.TrimSpace(os.Getenv("R2_ENDPOINT"))
		if endpoint == "" {
			if accountID := strings.TrimSpace(os.Getenv("R2_ACCOUNT_ID")); accountID != "" {
				endpoint = "https://" + accountID + ".r2.cloudflarestorage.com"
			}
		}
		bucket := strings.TrimSpace(os.Getenv("R2_BUCKET"))
		accessKeyID := strings.TrimSpace(os.Getenv("R2_ACCESS_KEY_ID"))
		secretAccessKey := strings.TrimSpace(os.Getenv("R2_SECRET_ACCESS_KEY"))
		if endpoint == "" || bucket == "" || accessKeyID == "" || secretAccessKey == "" {
			log.Fatalf("R2_ENDPOINT (or R2_ACCOUNT_ID), R2_BUCKET, R2_ACCESS_KEY_ID, and R2_SECRET_ACCESS_KEY are required when FILE_STORAGE_PROVIDER is r2 (or unset); set FILE_STORAGE_PROVIDER=local or disabled for local development without R2 credentials")
		}
		parsed, err := url.Parse(endpoint)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" || parsed.RawQuery != "" || parsed.Fragment != "" {
			log.Fatalf("invalid R2_ENDPOINT %q: must be an http or https URL without query or fragment", endpoint)
		}
		storage, err := handler.NewR2FileStorage(handler.R2FileStorageConfig{
			Endpoint:        endpoint,
			Bucket:          bucket,
			AccessKeyID:     accessKeyID,
			SecretAccessKey: secretAccessKey,
		})
		if err != nil {
			log.Fatalf("failed to initialize R2 file storage: %v", err)
		}
		log.Printf("file storage enabled with Cloudflare R2 (%s, bucket=%s)", parsed.Redacted(), bucket)
		return storage
	case "local":
		dir := strings.TrimSpace(os.Getenv("FILE_STORAGE_LOCAL_DIR"))
		if dir == "" {
			dir = "uploads"
		}
		storage, err := handler.NewLocalFileStorage(dir)
		if err != nil {
			log.Fatalf("failed to initialize local file storage: %v", err)
		}
		log.Printf("file storage enabled with local directory (%s)", dir)
		return storage
	case "disabled":
		log.Printf("file storage disabled (FILE_STORAGE_PROVIDER=disabled)")
		return nil
	default:
		log.Fatalf("invalid FILE_STORAGE_PROVIDER %q: must be r2, local, or disabled", provider)
		return nil
	}
}

// buildNotifier は、質問と回答の投稿を知らせる traQ の Webhook を設定する。
// TRAQ_WEBHOOK_ID が未設定なら通知しない。
func buildNotifier() (handler.Notifier, string) {
	webhookID := strings.TrimSpace(os.Getenv("TRAQ_WEBHOOK_ID"))
	if webhookID == "" {
		log.Printf("traQ webhook notification disabled (TRAQ_WEBHOOK_ID is not set)")
		return nil, ""
	}
	appBaseURL := strings.TrimSpace(os.Getenv("APP_BASE_URL"))
	parsedApp, err := url.Parse(appBaseURL)
	if err != nil || (parsedApp.Scheme != "http" && parsedApp.Scheme != "https") || parsedApp.Host == "" || parsedApp.RawQuery != "" || parsedApp.Fragment != "" {
		log.Fatalf("invalid APP_BASE_URL %q: an http or https URL without query or fragment is required when TRAQ_WEBHOOK_ID is set", appBaseURL)
	}
	baseURL := strings.TrimSpace(os.Getenv("TRAQ_API_BASE_URL"))
	if baseURL == "" {
		baseURL = handler.DefaultTraQAPIBaseURL
	}
	parsed, err := url.Parse(baseURL)
	if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" || parsed.RawQuery != "" || parsed.Fragment != "" {
		log.Fatalf("invalid TRAQ_API_BASE_URL %q: must be an http or https URL without query or fragment", baseURL)
	}
	secret := os.Getenv("TRAQ_WEBHOOK_SECRET")
	log.Printf("traQ webhook notification enabled (%s, signed=%t)", parsed.Redacted(), strings.TrimSpace(secret) != "")
	return handler.NewTraQWebhookNotifier(baseURL, webhookID, secret, nil), appBaseURL
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
