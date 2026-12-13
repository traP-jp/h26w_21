package migrations_test

import (
	"context"
	"testing"

	"github.com/traP-jp/h26w_21/server/migrations"
	"github.com/traP-jp/h26w_21/server/testutil"
)

// up.sql は CREATE TABLE IF NOT EXISTS で書くため、down.sql が何もしなくても
// up → down → up は通ってしまう。down の後にテーブルが消えていることも確かめる。
func TestUpDownUp(t *testing.T) {
	t.Parallel()
	dsn := testutil.StartMySQL(t, context.Background())
	db := testutil.ConnectDB(t, dsn)
	t.Cleanup(func() { _ = db.Close() })

	tableCount := func() int {
		t.Helper()
		var count int
		err := db.Get(&count, `
			SELECT COUNT(*) FROM information_schema.tables
			WHERE table_schema = DATABASE() AND table_name <> 'schema_migrations'`)
		if err != nil {
			t.Fatal(err)
		}
		return count
	}

	if err := migrations.Up(dsn); err != nil {
		t.Fatalf("up: %v", err)
	}
	created := tableCount()
	if created == 0 {
		t.Fatal("up created no tables")
	}
	if err := migrations.Up(dsn); err != nil {
		t.Fatalf("up when already up to date: %v", err)
	}

	if err := migrations.Down(dsn); err != nil {
		t.Fatalf("down: %v", err)
	}
	if left := tableCount(); left != 0 {
		t.Fatalf("down left %d tables", left)
	}

	if err := migrations.Up(dsn); err != nil {
		t.Fatalf("up after down: %v", err)
	}
	if again := tableCount(); again != created {
		t.Fatalf("up after down created %d tables, want %d", again, created)
	}
}
