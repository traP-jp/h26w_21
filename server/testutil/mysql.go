// Package testutil は、テストで使う MySQL コンテナの起動と接続をまとめる。
package testutil

import (
	"context"
	"fmt"
	"strings"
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
	if testing.Short() {
		t.Skip("requires a MySQL container")
	}
	dsn, stop, err := StartMySQLContainer(ctx)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = stop() })
	return dsn
}

// StartMySQLContainer は共有できる MySQL コンテナの DSN と、終了時に呼ぶ停止関数を返す。
func StartMySQLContainer(ctx context.Context) (string, func() error, error) {
	req := testcontainers.ContainerRequest{
		// 本番（NeoShowcase）と同じ MariaDB で、MySQL にしかない構文を使っていないか確かめる。
		Image:        "mariadb:11.4",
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
		_ = testcontainers.TerminateContainer(container)
		return "", nil, fmt.Errorf("start mysql container: %w", err)
	}

	stop := func() error { return testcontainers.TerminateContainer(container) }

	host, err := container.Host(ctx)
	if err != nil {
		_ = stop()
		return "", nil, fmt.Errorf("mysql container host: %w", err)
	}

	port, err := container.MappedPort(ctx, "3306/tcp")
	if err != nil {
		_ = stop()
		return "", nil, fmt.Errorf("mysql container port: %w", err)
	}

	dsn := fmt.Sprintf("app:app@tcp(%s:%s)/app?parseTime=true&multiStatements=true", host, port.Port())
	return dsn, stop, nil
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

// ResetTables は共有するテスト用 DB のテーブルを取り除く。
func ResetTables(t *testing.T, db *sqlx.DB) {
	t.Helper()
	ctx := t.Context()
	var tables []string
	if err := db.SelectContext(ctx, &tables, `SELECT table_name FROM information_schema.tables WHERE table_schema = DATABASE()`); err != nil {
		t.Fatal(err)
	}
	conn, err := db.Connx(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	// テスト用 DB だけを対象にし、同じ接続で参照の検査を戻す。
	if _, err := conn.ExecContext(ctx, `SET SESSION foreign_key_checks = 0`); err != nil {
		t.Fatal(err)
	}
	defer func() {
		if _, err := conn.ExecContext(ctx, `SET SESSION foreign_key_checks = 1`); err != nil {
			t.Errorf("restore foreign key checks: %v", err)
		}
	}()
	for _, table := range tables {
		identifier := "`" + strings.ReplaceAll(table, "`", "``") + "`"
		if _, err := conn.ExecContext(ctx, `DROP TABLE `+identifier); err != nil {
			t.Fatal(err)
		}
	}
}
