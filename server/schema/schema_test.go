package schema

import (
	"bytes"
	"context"
	"strings"
	"testing"

	"github.com/jmoiron/sqlx"

	"github.com/traP-jp/h26w_21/server/testutil"
)

// docs/migration.md に書いた sqldef の振る舞いを、実際の MySQL で確かめる。
// sqldef を更新して振る舞いが変わったら、ここが失敗する。
func TestApply(t *testing.T) {
	dsn := testutil.StartMySQL(t, context.Background())
	db := testutil.ConnectDB(t, dsn)
	t.Cleanup(func() { _ = db.Close() })

	t.Run("schema.sql を適用でき、2 回目は何もしない", func(t *testing.T) {
		resetTables(t, db)
		if err := Apply(dsn); err != nil {
			t.Fatal(err)
		}
		if out := mustApply(t, dsn, desired); out != "" {
			t.Fatalf("second apply changed the schema:\n%s", out)
		}
	})

	t.Run("列を消しても DROP はスキップされ、データは残る", func(t *testing.T) {
		resetTables(t, db)
		mustApply(t, dsn, `CREATE TABLE users (id INT PRIMARY KEY, name VARCHAR(32) NOT NULL, memo TEXT);`)
		mustExec(t, db, `INSERT INTO users VALUES (1, 'alice', 'note')`)

		out := mustApply(t, dsn, `CREATE TABLE users (id INT PRIMARY KEY, name VARCHAR(32) NOT NULL);`)
		if !strings.Contains(out, "Skipped") || !strings.Contains(out, "DROP COLUMN") {
			t.Fatalf("drop was not reported as skipped:\n%s", out)
		}
		if memo := mustGetString(t, db, `SELECT memo FROM users WHERE id = 1`); memo != "note" {
			t.Fatalf("memo = %q", memo)
		}
	})

	t.Run("@renamed なしで列名を変えると、空の列が足され、古い列が残る", func(t *testing.T) {
		resetTables(t, db)
		mustApply(t, dsn, `CREATE TABLE users (id INT PRIMARY KEY, name VARCHAR(32) NOT NULL);`)
		mustExec(t, db, `INSERT INTO users VALUES (1, 'alice')`)

		mustApply(t, dsn, `CREATE TABLE users (id INT PRIMARY KEY, display_name VARCHAR(32) NOT NULL);`)
		if name := mustGetString(t, db, `SELECT display_name FROM users WHERE id = 1`); name != "" {
			t.Fatalf("display_name = %q, want empty", name)
		}
		if name := mustGetString(t, db, `SELECT name FROM users WHERE id = 1`); name != "alice" {
			t.Fatalf("old column name = %q", name)
		}
	})

	t.Run("@renamed を付けると列名が変わり、データは残る。注記を残しても次からは何もしない", func(t *testing.T) {
		resetTables(t, db)
		mustApply(t, dsn, `CREATE TABLE users (id INT PRIMARY KEY, name VARCHAR(32) NOT NULL);`)
		mustExec(t, db, `INSERT INTO users VALUES (1, 'alice')`)

		renamed := `CREATE TABLE users (
			id INT PRIMARY KEY,
			display_name VARCHAR(32) NOT NULL -- @renamed from=name
		);`
		mustApply(t, dsn, renamed)
		if name := mustGetString(t, db, `SELECT display_name FROM users WHERE id = 1`); name != "alice" {
			t.Fatalf("display_name = %q", name)
		}
		if out := mustApply(t, dsn, renamed); out != "" {
			t.Fatalf("applying the annotation again changed the schema:\n%s", out)
		}
	})

	t.Run("@renamed を付けるとテーブル名が変わり、データは残る", func(t *testing.T) {
		resetTables(t, db)
		mustApply(t, dsn, `CREATE TABLE members (id INT PRIMARY KEY, name VARCHAR(32) NOT NULL);`)
		mustExec(t, db, `INSERT INTO members VALUES (1, 'alice')`)

		mustApply(t, dsn, `CREATE TABLE users ( -- @renamed from=members
			id INT PRIMARY KEY,
			name VARCHAR(32) NOT NULL
		);`)
		if name := mustGetString(t, db, `SELECT name FROM users WHERE id = 1`); name != "alice" {
			t.Fatalf("name = %q", name)
		}
	})

	t.Run("行があるテーブルに NOT NULL の列を既定値なしで足すと、型の暗黙の値で埋まる", func(t *testing.T) {
		resetTables(t, db)
		mustApply(t, dsn, `CREATE TABLE users (id INT PRIMARY KEY);`)
		mustExec(t, db, `INSERT INTO users VALUES (1)`)

		mustApply(t, dsn, `CREATE TABLE users (id INT PRIMARY KEY, name VARCHAR(32) NOT NULL);`)
		if name := mustGetString(t, db, `SELECT name FROM users WHERE id = 1`); name != "" {
			t.Fatalf("name = %q, want empty", name)
		}
	})

	t.Run("入りきらないデータがあると、型を縮める変更は失敗する", func(t *testing.T) {
		resetTables(t, db)
		mustApply(t, dsn, `CREATE TABLE users (id INT PRIMARY KEY, name VARCHAR(32) NOT NULL);`)
		mustExec(t, db, `INSERT INTO users VALUES (1, 'a long name')`)

		var out bytes.Buffer
		if err := apply(dsn, `CREATE TABLE users (id INT PRIMARY KEY, name VARCHAR(4) NOT NULL);`, &out); err == nil {
			t.Fatalf("shrinking the column succeeded:\n%s", out.String())
		}
		if name := mustGetString(t, db, `SELECT name FROM users WHERE id = 1`); name != "a long name" {
			t.Fatalf("name = %q", name)
		}
	})
}

func mustApply(t *testing.T, dsn, desiredSQL string) string {
	t.Helper()
	var out bytes.Buffer
	if err := apply(dsn, desiredSQL, &out); err != nil {
		t.Fatalf("apply: %v\n%s", err, out.String())
	}
	return out.String()
}

func mustExec(t *testing.T, db *sqlx.DB, query string) {
	t.Helper()
	if _, err := db.Exec(query); err != nil {
		t.Fatal(err)
	}
}

func mustGetString(t *testing.T, db *sqlx.DB, query string) string {
	t.Helper()
	var value string
	if err := db.Get(&value, query); err != nil {
		t.Fatal(err)
	}
	return value
}

// resetTables は DB のテーブルをすべて消す。外部キーがあっても消せるよう、確認を一時的に止める。
func resetTables(t *testing.T, db *sqlx.DB) {
	t.Helper()
	var tables []string
	if err := db.Select(&tables, `SELECT table_name FROM information_schema.tables WHERE table_schema = DATABASE()`); err != nil {
		t.Fatal(err)
	}
	conn, err := db.Connx(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	if _, err := conn.ExecContext(context.Background(), `SET FOREIGN_KEY_CHECKS = 0`); err != nil {
		t.Fatal(err)
	}
	for _, table := range tables {
		if _, err := conn.ExecContext(context.Background(), "DROP TABLE `"+table+"`"); err != nil {
			t.Fatal(err)
		}
	}
	if _, err := conn.ExecContext(context.Background(), `SET FOREIGN_KEY_CHECKS = 1`); err != nil {
		t.Fatal(err)
	}
}
