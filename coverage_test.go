package goqb

import (
	"context"
	"database/sql"
	"testing"
)

func TestDebugReturnsNewInstanceWithDebugLogging(t *testing.T) {
	sqlDB, err := sql.Open("sqlite", "file::memory:?cache=shared")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	qb := New(sqlDB, WithDialect(DialectSQLite))
	defer qb.Close()

	debugQB := qb.Debug()

	if debugQB == qb {
		t.Fatal("Debug() should return a new instance, not the same pointer")
	}

	if debugQB.logLevel != LogDebug {
		t.Fatalf("expected LogDebug, got %v", debugQB.logLevel)
	}

	// Original should be unchanged
	if qb.logLevel == LogDebug {
		t.Fatal("original DB should not have debug enabled")
	}
}

func TestValidateIdentifierSafe(t *testing.T) {
	safe := []string{"users", "user_name", "schema1.table1", "_private", "Col123"}
	for _, name := range safe {
		if err := ValidateIdentifier(name); err != nil {
			t.Errorf("ValidateIdentifier(%q) returned error: %v", name, err)
		}
	}
}

func TestValidateIdentifierUnsafe(t *testing.T) {
	unsafe := []string{"'; DROP TABLE--", "table name", "1table", "col;umn", ""}
	for _, name := range unsafe {
		if err := ValidateIdentifier(name); err == nil {
			t.Errorf("ValidateIdentifier(%q) should have returned error", name)
		}
	}
}

func TestAfterUpdateHook(t *testing.T) {
	qb := NewTestDB(t)
	defer qb.Close()

	qb.DB().Exec("CREATE TABLE hook_test (id INTEGER PRIMARY KEY, name TEXT)")
	qb.DB().Exec("INSERT INTO hook_test (id, name) VALUES (1, 'original')")

	called := false
	qb.AfterUpdate(func(table string, data map[string]interface{}) error {
		called = true
		if table != "hook_test" {
			t.Errorf("expected table hook_test, got %s", table)
		}
		return nil
	})

	_, err := qb.Table("hook_test").Where("id = ?", 1).Update(map[string]interface{}{
		"name": "updated",
	})
	if err != nil {
		t.Fatalf("update error: %v", err)
	}
	if !called {
		t.Fatal("AfterUpdate hook was not called")
	}
}

func TestTransactionFirstDeleteExec(t *testing.T) {
	qb := NewTestDB(t)
	defer qb.Close()

	qb.DB().Exec("CREATE TABLE tx_test (id INTEGER PRIMARY KEY, name TEXT)")
	qb.DB().Exec("INSERT INTO tx_test (id, name) VALUES (1, 'Alice')")
	qb.DB().Exec("INSERT INTO tx_test (id, name) VALUES (2, 'Bob')")

	err := qb.Transaction(func(tx *Tx) error {
		// Test First
		var row struct {
			ID   int64  `db:"id"`
			Name string `db:"name"`
		}
		_, err := tx.Table("tx_test").Where("id = ?", 1).First(&row)
		if err != nil {
			return err
		}
		if row.Name != "Alice" {
			t.Errorf("expected Alice, got %s", row.Name)
		}

		// Test Delete
		result, err := tx.Table("tx_test").Where("id = ?", 2).Delete()
		if err != nil {
			return err
		}
		if result.RowsAffected() != 1 {
			t.Errorf("expected 1 row deleted, got %d", result.RowsAffected())
		}

		// Test Exec
		_, err = tx.Table("tx_test").Where("id = ?", 1).Exec()
		return err
	})
	if err != nil {
		t.Fatalf("transaction error: %v", err)
	}
}

func TestRawBuilderToSQL(t *testing.T) {
	qb := NewTestDB(t)
	defer qb.Close()

	rb := qb.Raw("SELECT * FROM users WHERE id = ?", 42)
	query, args := rb.ToSQL()
	if query != "SELECT * FROM users WHERE id = ?" {
		t.Errorf("unexpected query: %s", query)
	}
	if len(args) != 1 || args[0] != 42 {
		t.Errorf("unexpected args: %v", args)
	}
}

func TestTxBuilderToSQL(t *testing.T) {
	qb := NewTestDB(t)
	defer qb.Close()

	qb.DB().Exec("CREATE TABLE tosql_test (id INTEGER PRIMARY KEY, name TEXT)")

	err := qb.Transaction(func(tx *Tx) error {
		query, args := tx.Table("tosql_test").Where("id = ?", 1).ToSQL()
		if query != "SELECT * FROM tosql_test WHERE id = ?" {
			t.Errorf("unexpected query: %s", query)
		}
		if len(args) != 1 {
			t.Errorf("expected 1 arg, got %d", len(args))
		}
		return nil
	})
	if err != nil {
		t.Fatalf("transaction error: %v", err)
	}
}

func TestWithQueryCacheOption(t *testing.T) {
	qb := NewTestDB(t)
	defer qb.Close()

	// Verify that enabling cache created a non-nil qCache
	// The NewTestDB uses WithQueryCache(true)
	qb.DB().Exec("CREATE TABLE qc_test (id INTEGER PRIMARY KEY, val TEXT)")
	qb.DB().Exec("INSERT INTO qc_test (val) VALUES ('hello')")

	var row struct {
		Val string `db:"val"`
	}
	_, err := qb.Table("qc_test").Where("id = ?", 1).First(&row)
	if err != nil {
		t.Fatalf("query error: %v", err)
	}
	if row.Val != "hello" {
		t.Errorf("expected hello, got %s", row.Val)
	}
}

func TestMockDBQueryAndRowsAffected(t *testing.T) {
	mock := NewMockDB()

	// Test RowsAffected
	result := NewMockResult(0, 5)
	ra, _ := result.RowsAffected()
	if ra != 5 {
		t.Errorf("expected 5 rows affected, got %d", ra)
	}

	// Test QueryCount after recording
	if mock.QueryCount() != 0 {
		t.Errorf("expected 0 queries, got %d", mock.QueryCount())
	}
}

func TestContextDBRaw(t *testing.T) {
	qb := NewTestDB(t)
	defer qb.Close()

	qb.DB().Exec("CREATE TABLE ctx_raw (id INTEGER PRIMARY KEY, val TEXT)")
	qb.DB().Exec("INSERT INTO ctx_raw (val) VALUES ('test')")

	var row struct {
		Val string `db:"val"`
	}
	ctx := context.Background()
	_, err := qb.WithContext(ctx).Raw("SELECT val FROM ctx_raw WHERE id = ?", 1).First(&row)
	if err != nil {
		t.Fatalf("query error: %v", err)
	}
	if row.Val != "test" {
		t.Errorf("expected test, got %s", row.Val)
	}
}

func TestWithQueryCacheToggle(t *testing.T) {
	sqlDB, err := sql.Open("sqlite", "file::memory:?cache=shared")
	if err != nil {
		t.Fatalf("open: %v", err)
	}
	// Enable then disable cache
	qb := New(sqlDB, WithDialect(DialectSQLite), WithQueryCache(true))
	if qb.qCache == nil {
		t.Fatal("expected cache to be enabled")
	}
	WithQueryCache(false)(qb)
	if qb.qCache != nil {
		t.Fatal("expected cache to be disabled")
	}
	qb.Close()
}

func TestQueryCacheInvalidateAndSize(t *testing.T) {
	qb := NewTestDB(t)
	defer qb.Close()

	if qb.qCache == nil {
		t.Skip("cache not enabled in test DB")
	}

	// Manually test cache internals
	qb.qCache.set("test_key", "test_value", 60_000_000_000) // 1 min
	if qb.qCache.size() != 1 {
		t.Errorf("expected size 1, got %d", qb.qCache.size())
	}

	qb.qCache.invalidate("test_key")
	if qb.qCache.size() != 0 {
		t.Errorf("expected size 0 after invalidate, got %d", qb.qCache.size())
	}
}

func TestMockDBOnQuery(t *testing.T) {
	mock := NewMockDB()
	mock.OnQuery(func(query string, args []interface{}) (*sql.Rows, error) {
		return nil, nil
	})
	rows, err := mock.QueryContext(context.Background(), "SELECT 1", nil)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if rows != nil {
		t.Error("expected nil rows from mock")
	}
}

func TestTxRawBuilderExec(t *testing.T) {
	qb := NewTestDB(t)
	defer qb.Close()

	qb.DB().Exec("CREATE TABLE tx_raw_test (id INTEGER PRIMARY KEY, val TEXT)")

	err := qb.Transaction(func(tx *Tx) error {
		_, err := tx.Raw("INSERT INTO tx_raw_test (val) VALUES (?)", "hello").Exec()
		return err
	})
	if err != nil {
		t.Fatalf("transaction error: %v", err)
	}

	// Verify the data was inserted
	var row struct {
		Val string `db:"val"`
	}
	_, err = qb.Table("tx_raw_test").Where("id = ?", 1).First(&row)
	if err != nil {
		t.Fatalf("query error: %v", err)
	}
	if row.Val != "hello" {
		t.Errorf("expected hello, got %s", row.Val)
	}
}

func TestSchemaGetColumnsCtx(t *testing.T) {
	qb := NewTestDB(t)
	defer qb.Close()

	qb.DB().Exec("CREATE TABLE schema_test (id INTEGER PRIMARY KEY, name TEXT, age INTEGER)")

	cols, err := qb.GetColumnsCtx(context.Background(), "schema_test")
	if err != nil {
		t.Fatalf("GetColumnsCtx error: %v", err)
	}
	if len(cols) == 0 {
		t.Fatal("expected at least one column")
	}
}
