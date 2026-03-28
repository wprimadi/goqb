package goqb

import (
	"context"
	"database/sql"
	"errors"
	"testing"
	"time"

	_ "modernc.org/sqlite"
)

// --- Connection Pool tests ---

func TestSetMaxOpenConns(t *testing.T) {
	qb := NewTestDB(t)
	defer qb.Close()
	qb.SetMaxOpenConns(10)
	qb.SetMaxIdleConns(5)
	qb.SetConnMaxLifetime(time.Minute)
	// No panic = success
}

func TestPing(t *testing.T) {
	qb := NewTestDB(t)
	defer qb.Close()
	if err := qb.Ping(); err != nil {
		t.Fatalf("ping: %v", err)
	}
}

func TestPingContext(t *testing.T) {
	qb := NewTestDB(t)
	defer qb.Close()
	if err := qb.PingContext(context.Background()); err != nil {
		t.Fatalf("ping ctx: %v", err)
	}
}

func TestDBAccessor(t *testing.T) {
	qb := NewTestDB(t)
	defer qb.Close()
	if qb.DB() == nil {
		t.Error("DB() returned nil")
	}
}

// --- WithContext tests ---

func TestWithContext(t *testing.T) {
	sqlDB, _ := sql.Open("sqlite", ":memory:")
	defer sqlDB.Close()
	_, _ = sqlDB.Exec("CREATE TABLE items (id INTEGER PRIMARY KEY, name TEXT)")

	qb := New(sqlDB, WithDialect(DialectSQLite))
	_, _ = qb.Table("items").Insert(map[string]interface{}{"id": 1, "name": "test"})

	ctx := context.Background()
	type Item struct {
		ID   int64  `db:"id"`
		Name string `db:"name"`
	}
	var items []Item
	_, err := qb.WithContext(ctx).Table("items").Get(&items)
	if err != nil {
		t.Fatalf("with context get: %v", err)
	}
	if len(items) != 1 {
		t.Errorf("expected 1, got %d", len(items))
	}
}

// --- Schema introspection tests ---

func TestHasTable(t *testing.T) {
	qb := NewTestDB(t)
	defer qb.Close()
	_, _ = qb.DB().Exec("CREATE TABLE test_tbl (id INTEGER PRIMARY KEY)")

	if !qb.HasTable("test_tbl") {
		t.Error("expected test_tbl to exist")
	}
	if qb.HasTable("nonexistent") {
		t.Error("expected nonexistent to not exist")
	}
}

func TestHasColumn(t *testing.T) {
	qb := NewTestDB(t)
	defer qb.Close()
	_, _ = qb.DB().Exec("CREATE TABLE cols (id INTEGER PRIMARY KEY, name TEXT)")

	if !qb.HasColumn("cols", "name") {
		t.Error("expected column name to exist")
	}
	if qb.HasColumn("cols", "missing") {
		t.Error("expected missing column to not exist")
	}
}

func TestGetColumns(t *testing.T) {
	qb := NewTestDB(t)
	defer qb.Close()
	_, _ = qb.DB().Exec("CREATE TABLE schema_test (id INTEGER PRIMARY KEY, name TEXT NOT NULL, email TEXT)")

	cols, err := qb.GetColumns("schema_test")
	if err != nil {
		t.Fatalf("get columns: %v", err)
	}
	if len(cols) != 3 {
		t.Fatalf("expected 3 columns, got %d", len(cols))
	}
	if cols[0].Name != "id" {
		t.Errorf("expected id, got %s", cols[0].Name)
	}
	// name is NOT NULL => nullable = false
	if cols[1].Nullable {
		t.Error("expected name to not be nullable")
	}
	// email has no NOT NULL => nullable = true
	if !cols[2].Nullable {
		t.Error("expected email to be nullable")
	}
}

// --- Hook tests ---

func TestBeforeInsertHook(t *testing.T) {
	qb := NewTestDB(t)
	defer qb.Close()
	_, _ = qb.DB().Exec("CREATE TABLE hooked (id INTEGER PRIMARY KEY, name TEXT)")

	var hookCalled bool
	qb.BeforeInsert(func(table string, data map[string]interface{}) error {
		hookCalled = true
		if table != "hooked" {
			t.Errorf("expected table hooked, got %s", table)
		}
		return nil
	})

	_, _ = qb.Table("hooked").Insert(map[string]interface{}{"name": "test"})
	if !hookCalled {
		t.Error("before insert hook was not called")
	}
}

func TestBeforeInsertHookAbort(t *testing.T) {
	qb := NewTestDB(t)
	defer qb.Close()
	_, _ = qb.DB().Exec("CREATE TABLE hooked2 (id INTEGER PRIMARY KEY, name TEXT)")

	qb.BeforeInsert(func(table string, data map[string]interface{}) error {
		return errors.New("abort")
	})

	_, err := qb.Table("hooked2").Insert(map[string]interface{}{"name": "test"})
	if err == nil {
		t.Error("expected error from aborted hook")
	}
}

func TestAfterInsertHook(t *testing.T) {
	qb := NewTestDB(t)
	defer qb.Close()
	_, _ = qb.DB().Exec("CREATE TABLE hooked3 (id INTEGER PRIMARY KEY, name TEXT)")

	var hookCalled bool
	qb.AfterInsert(func(table string, data map[string]interface{}) error {
		hookCalled = true
		return nil
	})

	_, _ = qb.Table("hooked3").Insert(map[string]interface{}{"name": "test"})
	if !hookCalled {
		t.Error("after insert hook was not called")
	}
}

func TestBeforeUpdateHook(t *testing.T) {
	qb := NewTestDB(t)
	defer qb.Close()
	_, _ = qb.DB().Exec("CREATE TABLE hooked4 (id INTEGER PRIMARY KEY, name TEXT)")
	_, _ = qb.Table("hooked4").Insert(map[string]interface{}{"id": 1, "name": "old"})

	var hookCalled bool
	qb.BeforeUpdate(func(table string, data map[string]interface{}) error {
		hookCalled = true
		return nil
	})

	_, _ = qb.Table("hooked4").Where("id = ?", 1).Update(map[string]interface{}{"name": "new"})
	if !hookCalled {
		t.Error("before update hook was not called")
	}
}

// --- Migration tests ---

func TestMigrate(t *testing.T) {
	qb := NewTestDB(t)
	defer qb.Close()

	migrations := []Migration{
		{ID: "001_create_users", Up: "CREATE TABLE mig_users (id INTEGER PRIMARY KEY, name TEXT)", Down: "DROP TABLE mig_users"},
		{ID: "002_add_email", Up: "ALTER TABLE mig_users ADD COLUMN email TEXT", Down: ""},
	}

	if err := qb.Migrate(migrations); err != nil {
		t.Fatalf("migrate: %v", err)
	}

	// Verify table was created
	if !qb.HasTable("mig_users") {
		t.Error("expected mig_users table")
	}
	if !qb.HasColumn("mig_users", "email") {
		t.Error("expected email column")
	}

	// Running again should be idempotent
	if err := qb.Migrate(migrations); err != nil {
		t.Fatalf("re-migrate: %v", err)
	}

	applied, _ := qb.GetAppliedMigrations()
	if len(applied) != 2 {
		t.Errorf("expected 2 applied, got %d", len(applied))
	}
}

func TestRollback(t *testing.T) {
	qb := NewTestDB(t)
	defer qb.Close()

	migrations := []Migration{
		{ID: "001_create", Up: "CREATE TABLE rb_test (id INTEGER PRIMARY KEY)", Down: "DROP TABLE rb_test"},
	}

	_ = qb.Migrate(migrations)
	if !qb.HasTable("rb_test") {
		t.Fatal("expected rb_test")
	}

	if err := qb.Rollback(migrations, 1); err != nil {
		t.Fatalf("rollback: %v", err)
	}
	if qb.HasTable("rb_test") {
		t.Error("expected rb_test to be dropped after rollback")
	}
}

// --- Testing utilities tests ---

func TestNewTestDB(t *testing.T) {
	qb := NewTestDB(t)
	defer qb.Close()
	if err := qb.Ping(); err != nil {
		t.Fatalf("test db ping: %v", err)
	}
}

func TestTestTransaction(t *testing.T) {
	qb := NewTestDB(t)
	defer qb.Close()
	_, _ = qb.DB().Exec("CREATE TABLE tx_test (id INTEGER PRIMARY KEY, name TEXT)")

	TestTransaction(t, qb, func(tx *Tx) {
		_, _ = tx.Table("tx_test").Insert(map[string]interface{}{"id": 1, "name": "temp"})
	})

	// Data should be rolled back
	count, _ := qb.Table("tx_test").Count()
	if count != 0 {
		t.Errorf("expected 0 after rollback, got %d", count)
	}
}

// --- Error sentinel tests ---

func TestErrNotFound(t *testing.T) {
	if !errors.Is(ErrNotFound, sql.ErrNoRows) {
		t.Error("ErrNotFound should be sql.ErrNoRows")
	}
}

func TestErrDuplicateKey(t *testing.T) {
	if ErrDuplicateKey == nil {
		t.Error("ErrDuplicateKey should not be nil")
	}
}

// --- Options tests ---

func TestWithPreparedStatements(t *testing.T) {
	sqlDB, _ := sql.Open("sqlite", ":memory:")
	defer sqlDB.Close()
	_, _ = sqlDB.Exec("CREATE TABLE ps_test (id INTEGER PRIMARY KEY, name TEXT)")

	qb := New(sqlDB, WithDialect(DialectSQLite), WithPreparedStatements(false))
	_, err := qb.Table("ps_test").Insert(map[string]interface{}{"id": 1, "name": "test"})
	if err != nil {
		t.Fatalf("insert without prepared: %v", err)
	}
}

func TestWithSlowQueryThreshold(t *testing.T) {
	sqlDB, _ := sql.Open("sqlite", ":memory:")
	defer sqlDB.Close()
	_, _ = sqlDB.Exec("CREATE TABLE sq_test (id INTEGER PRIMARY KEY)")

	// Set a very low threshold to trigger slow query log
	qb := New(sqlDB, WithDialect(DialectSQLite), WithSlowQueryThreshold(time.Nanosecond), WithDebug(true))
	_, _ = qb.Table("sq_test").Insert(map[string]interface{}{"id": 1})
	// No panic = success (the warning is logged)
}
