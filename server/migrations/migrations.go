// Package migrations は、このディレクトリの SQL ファイルをバイナリに埋め込み、DB に適用する。
// ファイル名は golang-migrate の形式（<番号>_<名前>.up.sql / .down.sql）にする。
package migrations

import (
	"database/sql"
	"embed"
	"errors"
	"fmt"

	"github.com/go-sql-driver/mysql"
	"github.com/golang-migrate/migrate/v4"
	migratemysql "github.com/golang-migrate/migrate/v4/database/mysql"
	"github.com/golang-migrate/migrate/v4/source/iofs"
)

//go:embed *.sql
var files embed.FS

// Up は、まだ適用していないマイグレーションを番号順にすべて適用する。
// DB がすでに最新なら何もしない。
func Up(dsn string) error {
	return run(dsn, func(m *migrate.Migrate) error { return m.Up() })
}

// Down は、適用済みのマイグレーションをすべて逆順に取り消す。テストで使う。
func Down(dsn string) error {
	return run(dsn, func(m *migrate.Migrate) error { return m.Down() })
}

// run は、アプリ本体とは別の接続を開いて action を実行する。
// golang-migrate は終了時に受け取った接続を閉じるため、本体の接続は渡さない。
func run(dsn string, action func(m *migrate.Migrate) error) error {
	config, err := mysql.ParseDSN(dsn)
	if err != nil {
		return err
	}
	// 1 つのファイルに複数の SQL 文を書けるようにする。
	config.MultiStatements = true
	db, err := sql.Open("mysql", config.FormatDSN())
	if err != nil {
		return err
	}

	source, err := iofs.New(files, ".")
	if err != nil {
		_ = db.Close()
		return err
	}
	driver, err := migratemysql.WithInstance(db, &migratemysql.Config{})
	if err != nil {
		_ = db.Close()
		return err
	}
	m, err := migrate.NewWithInstance("iofs", source, "mysql", driver)
	if err != nil {
		_ = db.Close()
		return err
	}
	defer m.Close()

	if err := action(m); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("migrate: %w", err)
	}
	return nil
}
