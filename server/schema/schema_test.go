package schema

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/go-sql-driver/mysql"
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
		testutil.ResetTables(t, db)
		if err := Apply(dsn); err != nil {
			t.Fatal(err)
		}
		if out := mustApply(t, dsn, desired); out != "" {
			t.Fatalf("second apply changed the schema:\n%s", out)
		}
	})

	t.Run("気になるが付いた質問の削除を制限する", func(t *testing.T) {
		testutil.ResetTables(t, db)
		if err := Apply(dsn); err != nil {
			t.Fatal(err)
		}
		mustExec(t, db, `INSERT INTO qa_questions (id, author_id, title, body, created_at, updated_at)
			VALUES (1, 'mock-alice', 'Question', 'Body', UTC_TIMESTAMP(6), UTC_TIMESTAMP(6))`)
		mustExec(t, db, `INSERT INTO qa_question_interests (question_id, traq_id) VALUES (1, 'mock-bob')`)

		_, err := db.Exec(`DELETE FROM qa_questions WHERE id = 1`)
		var mysqlErr *mysql.MySQLError
		if !errors.As(err, &mysqlErr) || mysqlErr.Number != 1451 {
			t.Fatalf("delete referenced question: got %v, want foreign-key error 1451", err)
		}
		if id := mustGetString(t, db, `SELECT traq_id FROM qa_question_interests WHERE question_id = 1`); id != "mock-bob" {
			t.Fatalf("interest after rejected delete belongs to %q, want mock-bob", id)
		}
	})

	t.Run("列を消しても DROP はスキップされ、データは残る", func(t *testing.T) {
		testutil.ResetTables(t, db)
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
		testutil.ResetTables(t, db)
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
		testutil.ResetTables(t, db)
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
		testutil.ResetTables(t, db)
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
		testutil.ResetTables(t, db)
		mustApply(t, dsn, `CREATE TABLE users (id INT PRIMARY KEY);`)
		mustExec(t, db, `INSERT INTO users VALUES (1)`)

		mustApply(t, dsn, `CREATE TABLE users (id INT PRIMARY KEY, name VARCHAR(32) NOT NULL);`)
		if name := mustGetString(t, db, `SELECT name FROM users WHERE id = 1`); name != "" {
			t.Fatalf("name = %q, want empty", name)
		}
	})

	t.Run("入りきらないデータがあると、型を縮める変更は失敗する", func(t *testing.T) {
		testutil.ResetTables(t, db)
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
