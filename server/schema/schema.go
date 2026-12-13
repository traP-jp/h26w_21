// Package schema は、schema.sql に書いた DB の形を sqldef で DB に反映する。
package schema

import (
	_ "embed"
	"fmt"
	"io"
	"log"
	"net"
	"strconv"

	"github.com/go-sql-driver/mysql"
	"github.com/sqldef/sqldef/v3/database"
	sqldefmysql "github.com/sqldef/sqldef/v3/database/mysql"
	"github.com/sqldef/sqldef/v3/parser"
	sqldefschema "github.com/sqldef/sqldef/v3/schema"
)

//go:embed schema.sql
var desired string

// Apply は、DB を schema.sql の形に合わせる。足りないテーブル・列・インデックスを作り、
// 違う定義を変更する。DROP を伴う変更はスキップする。実行した SQL は標準出力に出す。
// DB がすでに schema.sql の形なら何もしない。
func Apply(dsn string) error {
	return apply(dsn, desired, log.Writer())
}

// apply は、DB を desiredSQL の形に合わせ、実行した SQL を out に書く。
// 処理の流れは sqldef の mysqldef コマンド（sqldef.Run）と同じで、エラーを値で返す。
func apply(dsn, desiredSQL string, out io.Writer) error {
	db, err := connect(dsn)
	if err != nil {
		return err
	}
	defer db.Close()

	// mysqldef コマンドの既定値と同じ設定にする。EnableDrop が false なので、DROP はスキップされる。
	db.SetGeneratorConfig(database.GeneratorConfig{ManageOwner: &database.ManageOwnerConfig{}})
	config := db.GetGeneratorConfig()

	current, err := db.ExportDDLs()
	if err != nil {
		return fmt.Errorf("read current schema: %w", err)
	}
	ddls, err := sqldefschema.GenerateIdempotentDDLs(sqldefschema.GeneratorModeMysql,
		database.NewParser(parser.ParserModeMysql), desiredSQL, current, config, db.GetDefaultSchema())
	if err != nil {
		return fmt.Errorf("compare schema: %w", err)
	}
	if len(ddls) == 0 {
		return nil
	}
	if err := database.RunDDLs(db, ddls, "", "", log.New(out, "schema: ", 0)); err != nil {
		return fmt.Errorf("apply schema: %w", err)
	}
	return nil
}

// connect は、サーバーと同じ DSN から sqldef 用の接続を開く。
func connect(dsn string) (database.Database, error) {
	config, err := mysql.ParseDSN(dsn)
	if err != nil {
		return nil, err
	}
	host, portText, err := net.SplitHostPort(config.Addr)
	if err != nil {
		return nil, fmt.Errorf("DB address %q: %w", config.Addr, err)
	}
	port, err := strconv.Atoi(portText)
	if err != nil {
		return nil, fmt.Errorf("DB port %q: %w", portText, err)
	}
	return sqldefmysql.NewDatabase(database.Config{
		DbName:   config.DBName,
		User:     config.User,
		Password: config.Passwd,
		Host:     host,
		Port:     port,
	})
}
