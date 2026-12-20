package schema

import (
	"bytes"
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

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
		mustExec(t, db, `INSERT INTO qa_questions (id, author_id, title, body, category, created_at, updated_at, last_activity_at)
			VALUES (1, 'mock-alice', 'Question', 'Body', 'programming', UTC_TIMESTAMP(6), UTC_TIMESTAMP(6), UTC_TIMESTAMP(6))`)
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

	t.Run("タグ・スタンプ・スタンプメンバーの削除参照を制限する", func(t *testing.T) {
		testutil.ResetTables(t, db)
		if err := Apply(dsn); err != nil {
			t.Fatal(err)
		}
		mustExec(t, db, `INSERT INTO qa_questions (id, author_id, title, body, category, created_at, updated_at, last_activity_at)
			VALUES (1, 'mock-alice', 'Question', 'Body', 'programming', UTC_TIMESTAMP(6), UTC_TIMESTAMP(6), UTC_TIMESTAMP(6))`)
		mustExec(t, db, `INSERT INTO qa_question_tags (question_id, position, tag) VALUES (1, 0, 'Vue')`)
		mustExec(t, db, `INSERT INTO qa_question_stamps (question_id, stamp_id, created_at)
			VALUES (1, '56bc4c03-1650-4c1a-8db3-879cf11c14be', UTC_TIMESTAMP(6))`)
		mustExec(t, db, `INSERT INTO qa_question_stamp_members (question_id, stamp_id, traq_id)
			VALUES (1, '56bc4c03-1650-4c1a-8db3-879cf11c14be', 'mock-bob')`)
		mustExec(t, db, `INSERT INTO qa_answers (id, question_id, author_id, body, created_at, updated_at)
			VALUES (1, 1, 'mock-bob', 'Answer', UTC_TIMESTAMP(6), UTC_TIMESTAMP(6))`)
		mustExec(t, db, `INSERT INTO qa_answer_stamps (answer_id, stamp_id, created_at)
			VALUES (1, '56bc4c03-1650-4c1a-8db3-879cf11c14be', UTC_TIMESTAMP(6))`)
		mustExec(t, db, `INSERT INTO qa_answer_stamp_members (answer_id, stamp_id, traq_id)
			VALUES (1, '56bc4c03-1650-4c1a-8db3-879cf11c14be', 'mock-bob')`)

		for _, stmt := range []string{
			`DELETE FROM qa_question_stamps WHERE question_id = 1 AND stamp_id = '56bc4c03-1650-4c1a-8db3-879cf11c14be'`,
			`DELETE FROM qa_answer_stamps WHERE answer_id = 1 AND stamp_id = '56bc4c03-1650-4c1a-8db3-879cf11c14be'`,
			`DELETE FROM qa_answers WHERE id = 1`,
			`DELETE FROM qa_questions WHERE id = 1`,
		} {
			_, err := db.Exec(stmt)
			var mysqlErr *mysql.MySQLError
			if !errors.As(err, &mysqlErr) || mysqlErr.Number != 1451 {
				t.Fatalf("%s: got %v, want foreign-key error 1451", stmt, err)
			}
		}
	})

	t.Run("旧スキーマから新 schema.sql を一括適用でき、2 回目は何もしない", func(t *testing.T) {
		testutil.ResetTables(t, db)
		oldSchema := `
CREATE TABLE qa_profiles (
  traq_id VARCHAR(32) CHARACTER SET ascii COLLATE ascii_bin PRIMARY KEY,
  display_name VARCHAR(32) NOT NULL
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4;

CREATE TABLE qa_questions (
  id INT PRIMARY KEY AUTO_INCREMENT,
  author_id VARCHAR(32) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  title VARCHAR(120) NOT NULL,
  body MEDIUMTEXT NOT NULL,
  category ENUM('algorithm', 'SysAd', 'graphics', 'sound', 'CTF', 'game', 'kaggle', 'Univ', '日常') CHARACTER SET utf8mb4 COLLATE utf8mb4_bin NOT NULL,
  status ENUM('open', 'closed') NOT NULL DEFAULT 'open',
  created_at DATETIME(6) NOT NULL,
  updated_at DATETIME(6) NOT NULL,
  INDEX qa_questions_created (created_at, id),
  INDEX qa_questions_category_created (category, created_at, id)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4;

CREATE TABLE qa_answers (
  id INT PRIMARY KEY AUTO_INCREMENT,
  question_id INT NOT NULL,
  author_id VARCHAR(32) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  body MEDIUMTEXT NOT NULL,
  created_at DATETIME(6) NOT NULL,
  updated_at DATETIME(6) NOT NULL,
  FOREIGN KEY (question_id) REFERENCES qa_questions (id),
  INDEX qa_answers_question_created (question_id, created_at, id)
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4;

CREATE TABLE qa_question_interests (
  question_id INT NOT NULL,
  traq_id VARCHAR(32) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,
  PRIMARY KEY (question_id, traq_id),
  FOREIGN KEY (question_id) REFERENCES qa_questions (id) ON DELETE RESTRICT
) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4;`
		mustApply(t, dsn, oldSchema)
		mustExec(t, db, `INSERT INTO qa_profiles (traq_id, display_name) VALUES ('mock-alice', 'Alice')`)

		out := mustApply(t, dsn, desired)
		if out == "" {
			t.Fatal("expected schema migration output, got empty")
		}
		if strings.Contains(out, "Skipped:") {
			t.Fatalf("unexpected skipped DDL in migration:\n%s", out)
		}
		t.Logf("migration DDLs:\n%s", out)
		if bio := mustGetString(t, db, `SELECT bio FROM qa_profiles WHERE traq_id = 'mock-alice'`); bio != "" {
			t.Fatalf("bio for existing profile = %q, want empty", bio)
		}

		if second := mustApply(t, dsn, desired); second != "" {
			t.Fatalf("second apply after migration changed the schema:\n%s", second)
		}
	})

	t.Run("スタンプメンバーに count 列を足すと既存行が 1 で埋まり、2 回目は何もしない", func(t *testing.T) {
		testutil.ResetTables(t, db)
		beforeCountColumn := strings.ReplaceAll(desired, "  count INT NOT NULL DEFAULT 1,\n", "")
		mustApply(t, dsn, beforeCountColumn)

		mustExec(t, db, `INSERT INTO qa_questions (id, author_id, title, body, category, created_at, updated_at, last_activity_at)
			VALUES (1, 'mock-alice', 'Question', 'Body', 'programming', UTC_TIMESTAMP(6), UTC_TIMESTAMP(6), UTC_TIMESTAMP(6))`)
		mustExec(t, db, `INSERT INTO qa_question_stamps (question_id, stamp_id, created_at)
			VALUES (1, '56bc4c03-1650-4c1a-8db3-879cf11c14be', UTC_TIMESTAMP(6))`)
		mustExec(t, db, `INSERT INTO qa_question_stamp_members (question_id, stamp_id, traq_id)
			VALUES (1, '56bc4c03-1650-4c1a-8db3-879cf11c14be', 'mock-bob')`)
		mustExec(t, db, `INSERT INTO qa_answers (id, question_id, author_id, body, created_at, updated_at)
			VALUES (1, 1, 'mock-bob', 'Answer', UTC_TIMESTAMP(6), UTC_TIMESTAMP(6))`)
		mustExec(t, db, `INSERT INTO qa_answer_stamps (answer_id, stamp_id, created_at)
			VALUES (1, '56bc4c03-1650-4c1a-8db3-879cf11c14be', UTC_TIMESTAMP(6))`)
		mustExec(t, db, `INSERT INTO qa_answer_stamp_members (answer_id, stamp_id, traq_id)
			VALUES (1, '56bc4c03-1650-4c1a-8db3-879cf11c14be', 'mock-bob')`)

		out := mustApply(t, dsn, desired)
		if out == "" {
			t.Fatal("expected schema migration output, got empty")
		}
		if strings.Contains(out, "Skipped:") {
			t.Fatalf("unexpected skipped DDL in migration:\n%s", out)
		}
		t.Logf("stamp count migration DDLs:\n%s", out)

		var qCount, aCount int
		if err := db.Get(&qCount, `SELECT count FROM qa_question_stamp_members WHERE question_id = 1 AND traq_id = 'mock-bob'`); err != nil {
			t.Fatal(err)
		}
		if err := db.Get(&aCount, `SELECT count FROM qa_answer_stamp_members WHERE answer_id = 1 AND traq_id = 'mock-bob'`); err != nil {
			t.Fatal(err)
		}
		if qCount != 1 || aCount != 1 {
			t.Fatalf("migrated counts = (%d, %d), want (1, 1)", qCount, aCount)
		}
		if second := mustApply(t, dsn, desired); second != "" {
			t.Fatalf("second apply after migration changed the schema:\n%s", second)
		}
	})

	t.Run("スタンプメンバーに created_at 列とインデックスを足すと既存行が埋まり、2 回目は何もしない", func(t *testing.T) {
		testutil.ResetTables(t, db)
		beforeCreatedAt := strings.ReplaceAll(desired, "  count INT NOT NULL DEFAULT 1,\n  created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),\n", "  count INT NOT NULL DEFAULT 1,\n")
		beforeCreatedAt = strings.ReplaceAll(beforeCreatedAt, "  INDEX qa_question_stamp_members_question_stamp_created (question_id, stamp_id, created_at, traq_id),\n", "")
		beforeCreatedAt = strings.ReplaceAll(beforeCreatedAt, "  INDEX qa_answer_stamp_members_answer_stamp_created (answer_id, stamp_id, created_at, traq_id),\n", "")
		mustApply(t, dsn, beforeCreatedAt)

		mustExec(t, db, `INSERT INTO qa_questions (id, author_id, title, body, category, created_at, updated_at, last_activity_at)
			VALUES (1, 'mock-alice', 'Question', 'Body', 'programming', UTC_TIMESTAMP(6), UTC_TIMESTAMP(6), UTC_TIMESTAMP(6))`)
		mustExec(t, db, `INSERT INTO qa_question_stamps (question_id, stamp_id, created_at)
			VALUES (1, '56bc4c03-1650-4c1a-8db3-879cf11c14be', UTC_TIMESTAMP(6))`)
		mustExec(t, db, `INSERT INTO qa_question_stamp_members (question_id, stamp_id, traq_id, count)
			VALUES (1, '56bc4c03-1650-4c1a-8db3-879cf11c14be', 'mock-bob', 2)`)
		mustExec(t, db, `INSERT INTO qa_answers (id, question_id, author_id, body, created_at, updated_at)
			VALUES (1, 1, 'mock-bob', 'Answer', UTC_TIMESTAMP(6), UTC_TIMESTAMP(6))`)
		mustExec(t, db, `INSERT INTO qa_answer_stamps (answer_id, stamp_id, created_at)
			VALUES (1, '56bc4c03-1650-4c1a-8db3-879cf11c14be', UTC_TIMESTAMP(6))`)
		mustExec(t, db, `INSERT INTO qa_answer_stamp_members (answer_id, stamp_id, traq_id, count)
			VALUES (1, '56bc4c03-1650-4c1a-8db3-879cf11c14be', 'mock-bob', 2)`)

		out := mustApply(t, dsn, desired)
		if out == "" {
			t.Fatal("expected schema migration output, got empty")
		}
		if strings.Contains(out, "Skipped:") {
			t.Fatalf("unexpected skipped DDL in migration:\n%s", out)
		}
		t.Logf("stamp member created_at migration DDLs:\n%s", out)

		var qCreatedAt, aCreatedAt time.Time
		if err := db.Get(&qCreatedAt, `SELECT created_at FROM qa_question_stamp_members WHERE question_id = 1 AND traq_id = 'mock-bob'`); err != nil {
			t.Fatal(err)
		}
		if err := db.Get(&aCreatedAt, `SELECT created_at FROM qa_answer_stamp_members WHERE answer_id = 1 AND traq_id = 'mock-bob'`); err != nil {
			t.Fatal(err)
		}
		if qCreatedAt.IsZero() || aCreatedAt.IsZero() {
			t.Fatalf("migrated created_at = (%v, %v), want non-zero", qCreatedAt, aCreatedAt)
		}
		if second := mustApply(t, dsn, desired); second != "" {
			t.Fatalf("second apply after migration changed the schema:\n%s", second)
		}
	})

	t.Run("qa_question_interests に created_at と last_read_answer_id とインデックスを足すと既存行が埋まり、2 回目は何もしない", func(t *testing.T) {
		testutil.ResetTables(t, db)
		beforeInterestUnread := strings.Replace(desired,
			"CREATE TABLE qa_question_interests (\n  question_id INT NOT NULL,\n  traq_id VARCHAR(32) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,\n  created_at DATETIME(6) NOT NULL DEFAULT CURRENT_TIMESTAMP(6),\n  last_read_answer_id INT NOT NULL DEFAULT 0,\n  PRIMARY KEY (question_id, traq_id),\n  INDEX qa_question_interests_question_created (question_id, created_at, traq_id),\n  INDEX qa_question_interests_traq_question (traq_id, question_id),\n  FOREIGN KEY (question_id) REFERENCES qa_questions (id) ON DELETE RESTRICT\n) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4;",
			"CREATE TABLE qa_question_interests (\n  question_id INT NOT NULL,\n  traq_id VARCHAR(32) CHARACTER SET ascii COLLATE ascii_bin NOT NULL,\n  PRIMARY KEY (question_id, traq_id),\n  FOREIGN KEY (question_id) REFERENCES qa_questions (id) ON DELETE RESTRICT\n) ENGINE = InnoDB DEFAULT CHARSET = utf8mb4;",
			1,
		)
		if beforeInterestUnread == desired {
			t.Fatal("failed to construct before-migration schema for qa_question_interests")
		}
		mustApply(t, dsn, beforeInterestUnread)

		mustExec(t, db, `INSERT INTO qa_questions (id, author_id, title, body, category, created_at, updated_at, last_activity_at)
			VALUES (1, 'mock-alice', 'Question', 'Body', 'programming', UTC_TIMESTAMP(6), UTC_TIMESTAMP(6), UTC_TIMESTAMP(6))`)
		mustExec(t, db, `INSERT INTO qa_question_interests (question_id, traq_id) VALUES (1, 'mock-bob')`)

		out := mustApply(t, dsn, desired)
		if out == "" {
			t.Fatal("expected schema migration output, got empty")
		}
		if strings.Contains(out, "Skipped:") {
			t.Fatalf("unexpected skipped DDL in migration:\n%s", out)
		}
		t.Logf("qa_question_interests migration DDLs:\n%s", out)

		var row struct {
			CreatedAt        time.Time `db:"created_at"`
			LastReadAnswerID int32     `db:"last_read_answer_id"`
		}
		if err := db.Get(&row, `SELECT created_at, last_read_answer_id FROM qa_question_interests WHERE question_id = 1 AND traq_id = 'mock-bob'`); err != nil {
			t.Fatal(err)
		}
		if row.CreatedAt.IsZero() || row.LastReadAnswerID != 0 {
			t.Fatalf("migrated interest row = %+v, want non-zero created_at and last_read_answer_id=0", row)
		}
		if second := mustApply(t, dsn, desired); second != "" {
			t.Fatalf("second apply after migration changed the schema:\n%s", second)
		}
	})

	t.Run("カテゴリを旧 10 種類から新 6 種類へ変更すると空テーブル状態で一括適用でき、2 回目は何もしない", func(t *testing.T) {
		testutil.ResetTables(t, db)
		beforeCategoryChange := strings.ReplaceAll(
			desired,
			"category ENUM('creation', 'programming', 'study', 'life', 'relationship', 'other') CHARACTER SET utf8mb4 COLLATE utf8mb4_bin NOT NULL,",
			"category ENUM('algorithm', 'CTF', 'Game', 'graphics', 'Kaggle', 'sound', 'SysAd', 'traP', 'univ', 'others') CHARACTER SET utf8mb4 COLLATE utf8mb4_bin NOT NULL,",
		)
		if beforeCategoryChange == desired {
			t.Fatal("failed to build pre-migration schema from desired schema.sql")
		}
		mustApply(t, dsn, beforeCategoryChange)

		out := mustApply(t, dsn, desired)
		if out == "" {
			t.Fatal("expected schema migration output, got empty")
		}
		if strings.Contains(out, "Skipped:") {
			t.Fatalf("unexpected skipped DDL in migration:\n%s", out)
		}
		t.Logf("category enum migration DDLs:\n%s", out)

		if second := mustApply(t, dsn, desired); second != "" {
			t.Fatalf("second apply after migration changed the schema:\n%s", second)
		}
	})

	t.Run("qa_questions に closed_at を足すと既存行は NULL になり、2 回目は何もしない", func(t *testing.T) {
		testutil.ResetTables(t, db)
		beforeClosedAt := strings.Replace(desired, "  closed_at DATETIME(6) NULL,\n", "", 1)
		if beforeClosedAt == desired {
			t.Fatal("failed to build pre-migration schema from desired schema.sql")
		}
		mustApply(t, dsn, beforeClosedAt)
		mustExec(t, db, `INSERT INTO qa_questions (id, author_id, title, body, category, status, created_at, updated_at, last_activity_at)
			VALUES
			(1, 'mock-alice', 'Open Question', 'Body', 'programming', 'open', '2026-12-15 01:00:00.000000', '2026-12-15 01:00:00.000000', '2026-12-15 01:00:00.000000'),
			(2, 'mock-alice', 'Closed Question', 'Body', 'programming', 'closed', '2026-12-15 01:00:00.000000', '2026-12-15 02:00:00.000000', '2026-12-15 01:10:00.000000')`)

		out := mustApply(t, dsn, desired)
		if out == "" {
			t.Fatal("expected schema migration output, got empty")
		}
		if strings.Contains(out, "Skipped:") {
			t.Fatalf("unexpected skipped DDL in migration:\n%s", out)
		}
		t.Logf("qa_questions closed_at migration DDLs:\n%s", out)

		// マイグレーション直後は open 行・既存 closed 行のどちらも closed_at が NULL であることを確認する。
		var openClosedAt, closedClosedAt sql.NullTime
		if err := db.Get(&openClosedAt, `SELECT closed_at FROM qa_questions WHERE id = 1`); err != nil {
			t.Fatal(err)
		}
		if err := db.Get(&closedClosedAt, `SELECT closed_at FROM qa_questions WHERE id = 2`); err != nil {
			t.Fatal(err)
		}
		if openClosedAt.Valid || closedClosedAt.Valid {
			t.Fatalf("closed_at right after migration = (open:%+v, closed:%+v), want both NULL", openClosedAt, closedClosedAt)
		}

		// 既存の closed 行に対してバックフィル SQL を適用し、open 行は NULL のまま保たれることを確認する。
		mustExec(t, db, `UPDATE qa_questions SET closed_at = updated_at WHERE status = 'closed' AND closed_at IS NULL`)
		if err := db.Get(&openClosedAt, `SELECT closed_at FROM qa_questions WHERE id = 1`); err != nil {
			t.Fatal(err)
		}
		if openClosedAt.Valid {
			t.Fatalf("open question closed_at = %v, want NULL", openClosedAt.Time)
		}
		if err := db.Get(&closedClosedAt, `SELECT closed_at FROM qa_questions WHERE id = 2`); err != nil {
			t.Fatal(err)
		}
		wantClosedAt := time.Date(2026, 12, 15, 2, 0, 0, 0, time.UTC)
		if !closedClosedAt.Valid || !closedClosedAt.Time.Equal(wantClosedAt) {
			t.Fatalf("closed question closed_at = %+v, want %v", closedClosedAt, wantClosedAt)
		}

		if second := mustApply(t, dsn, desired); second != "" {
			t.Fatalf("second apply after migration changed the schema:\n%s", second)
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
