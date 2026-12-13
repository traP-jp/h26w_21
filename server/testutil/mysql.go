// Package testutil は、テストで使う MySQL コンテナの起動と接続をまとめる。
package testutil

import (
	"context"
	"fmt"
	"testing"
	"time"

	_ "github.com/go-sql-driver/mysql"
	"github.com/jmoiron/sqlx"
	"github.com/testcontainers/testcontainers-go"
	"github.com/testcontainers/testcontainers-go/wait"
)

// StartMySQL は MySQL のコンテナを起動し、その DSN を返す。コンテナはテストの終了時に止める。
func StartMySQL(t *testing.T, ctx context.Context) string {
	t.Helper()

	req := testcontainers.ContainerRequest{
		Image:        "mysql:8.4",
		ExposedPorts: []string{"3306/tcp"},
		Env: map[string]string{
			"MYSQL_ROOT_PASSWORD": "root",
			"MYSQL_DATABASE":      "app",
			"MYSQL_USER":          "app",
			"MYSQL_PASSWORD":      "app",
		},
		WaitingFor: wait.ForListeningPort("3306/tcp").WithStartupTimeout(2 * time.Minute),
	}

	container, err := testcontainers.GenericContainer(ctx, testcontainers.GenericContainerRequest{
		ContainerRequest: req,
		Started:          true,
	})
	if err != nil {
		t.Fatalf("start mysql container: %v", err)
	}

	t.Cleanup(func() {
		_ = container.Terminate(ctx)
	})

	host, err := container.Host(ctx)
	if err != nil {
		t.Fatalf("mysql container host: %v", err)
	}

	port, err := container.MappedPort(ctx, "3306/tcp")
	if err != nil {
		t.Fatalf("mysql container port: %v", err)
	}

	return fmt.Sprintf("app:app@tcp(%s:%s)/app?parseTime=true&multiStatements=true", host, port.Port())
}

// ConnectDB は、MySQL が接続を受け付けるようになるまで待ってから接続する。
func ConnectDB(t *testing.T, dsn string) *sqlx.DB {
	t.Helper()

	const attempts = 60
	var lastErr error
	for i := 0; i < attempts; i++ {
		db, err := sqlx.Connect("mysql", dsn)
		if err == nil {
			return db
		}
		lastErr = err
		time.Sleep(1 * time.Second)
	}

	t.Fatalf("connect db: %v", lastErr)
	return nil
}
