package goqb

import (
	"database/sql"
	"errors"
	"testing"

	_ "modernc.org/sqlite"
)

// --- Dialect placeholder tests ---

func TestMySQLPlaceholder(t *testing.T) {
	d := MySQLDialect{}
	if p := d.Placeholder(1); p != "?" {
		t.Errorf("expected ?, got %s", p)
	}
	if p := d.Placeholder(5); p != "?" {
		t.Errorf("expected ?, got %s", p)
	}
}

func TestPostgresPlaceholder(t *testing.T) {
	d := PostgresDialect{}
	tests := []struct {
		idx      int
		expected string
	}{
		{1, "$1"}, {2, "$2"}, {10, "$10"},
	}
	for _, tt := range tests {
		if p := d.Placeholder(tt.idx); p != tt.expected {
			t.Errorf("expected %s, got %s", tt.expected, p)
		}
	}
}

func TestSQLitePlaceholder(t *testing.T) {
	d := SQLiteDialect{}
	if p := d.Placeholder(1); p != "?" {
		t.Errorf("expected ?, got %s", p)
	}
}

// --- Quote tests ---

func TestMySQLQuote(t *testing.T) {
	d := MySQLDialect{}
	if q := d.Quote("users"); q != "`users`" {
		t.Errorf("expected `users`, got %s", q)
	}
}

func TestPostgresQuote(t *testing.T) {
	d := PostgresDialect{}
	if q := d.Quote("users"); q != `"users"` {
		t.Errorf(`expected "users", got %s`, q)
	}
}

func TestSQLiteQuote(t *testing.T) {
	d := SQLiteDialect{}
	if q := d.Quote("users"); q != `"users"` {
		t.Errorf(`expected "users", got %s`, q)
	}
}

// --- Name tests ---

func TestDialectNames(t *testing.T) {
	if (MySQLDialect{}).Name() != "mysql" {
		t.Error("expected mysql")
	}
	if (PostgresDialect{}).Name() != "postgres" {
		t.Error("expected postgres")
	}
	if (SQLiteDialect{}).Name() != "sqlite" {
		t.Error("expected sqlite")
	}
}

// --- SupportsReturning tests ---

func TestSupportsReturning(t *testing.T) {
	if (MySQLDialect{}).SupportsReturning() {
		t.Error("MySQL should not support RETURNING")
	}
	if !(PostgresDialect{}).SupportsReturning() {
		t.Error("Postgres should support RETURNING")
	}
	if (SQLiteDialect{}).SupportsReturning() {
		t.Error("SQLite should not support RETURNING")
	}
}

// --- ReplacePlaceholders tests ---

func TestReplacePlaceholdersMySQL(t *testing.T) {
	query := "SELECT * FROM users WHERE id = ? AND name = ?"
	result := ReplacePlaceholders(query, DialectMySQL)
	if result != query {
		t.Errorf("MySQL should keep ?, got %s", result)
	}
}

func TestReplacePlaceholdersPostgres(t *testing.T) {
	query := "SELECT * FROM users WHERE id = ? AND name = ?"
	result := ReplacePlaceholders(query, DialectPostgres)
	expected := "SELECT * FROM users WHERE id = $1 AND name = $2"
	if result != expected {
		t.Errorf("expected %s, got %s", expected, result)
	}
}

func TestReplacePlaceholdersNoPlaceholders(t *testing.T) {
	query := "SELECT * FROM users"
	result := ReplacePlaceholders(query, DialectPostgres)
	if result != query {
		t.Errorf("expected no change, got %s", result)
	}
}

// --- UpsertSQL tests ---

func TestMySQLUpsertSQL(t *testing.T) {
	sql := MySQLDialect{}.UpsertSQL("users",
		[]string{"id", "name", "email"},
		[]string{"id"},
		[]string{"name", "email"},
	)
	expected := "ON DUPLICATE KEY UPDATE `name` = VALUES(`name`), `email` = VALUES(`email`)"
	if sql != expected {
		t.Errorf("expected %s, got %s", expected, sql)
	}
}

func TestPostgresUpsertSQL(t *testing.T) {
	sql := PostgresDialect{}.UpsertSQL("users",
		[]string{"id", "name", "email"},
		[]string{"id"},
		[]string{"name", "email"},
	)
	expected := `ON CONFLICT ("id") DO UPDATE SET "name" = EXCLUDED."name", "email" = EXCLUDED."email"`
	if sql != expected {
		t.Errorf("expected %s, got %s", expected, sql)
	}
}

func TestSQLiteUpsertSQL(t *testing.T) {
	sql := SQLiteDialect{}.UpsertSQL("users",
		[]string{"id", "name", "email"},
		[]string{"id"},
		[]string{"name", "email"},
	)
	expected := `ON CONFLICT ("id") DO UPDATE SET "name" = excluded."name", "email" = excluded."email"`
	if sql != expected {
		t.Errorf("expected %s, got %s", expected, sql)
	}
}

// --- WithDialect option test ---

func TestWithDialect(t *testing.T) {
	sqlDB, _ := sql.Open("sqlite", ":memory:")
	defer sqlDB.Close()

	qb := New(sqlDB, WithDialect(DialectSQLite))
	if qb.dialect.Name() != "sqlite" {
		t.Errorf("expected sqlite dialect, got %s", qb.dialect.Name())
	}
}

// --- Upsert integration test (SQLite) ---

func TestUpsertSQLite(t *testing.T) {
	sqlDB, _ := sql.Open("sqlite", ":memory:")
	defer sqlDB.Close()

	_, err := sqlDB.Exec(`CREATE TABLE items (
		id INTEGER PRIMARY KEY,
		name TEXT NOT NULL,
		value INTEGER NOT NULL
	)`)
	if err != nil {
		t.Fatal(err)
	}

	qb := New(sqlDB, WithDialect(DialectSQLite), WithDebug(true))

	// Insert first
	_, err = qb.Table("items").Insert(map[string]interface{}{
		"id": 1, "name": "item1", "value": 100,
	})
	if err != nil {
		t.Fatalf("initial insert: %v", err)
	}

	// Upsert should update the existing value
	_, err = qb.Table("items").Upsert(map[string]interface{}{
		"id": 1, "name": "item1", "value": 200,
	}, "id")
	if err != nil {
		t.Fatalf("upsert: %v", err)
	}

	// Verify
	var item struct {
		ID    int    `db:"id"`
		Name  string `db:"name"`
		Value int    `db:"value"`
	}
	_, err = qb.Table("items").Where("id = ?", 1).First(&item)
	if err != nil {
		t.Fatalf("verify: %v", err)
	}
	if item.Value != 200 {
		t.Errorf("expected value 200 after upsert, got %d", item.Value)
	}
}

// --- InsertReturning not supported test ---

func TestInsertReturningNotSupported(t *testing.T) {
	sqlDB, _ := sql.Open("sqlite", ":memory:")
	defer sqlDB.Close()
	_, _ = sqlDB.Exec("CREATE TABLE t (id INTEGER PRIMARY KEY, name TEXT)")

	qb := New(sqlDB, WithDialect(DialectSQLite))
	var dest struct {
		ID int64 `db:"id"`
	}
	_, err := qb.Table("t").InsertReturning(
		map[string]interface{}{"name": "test"},
		&dest, "id",
	)
	if err == nil {
		t.Fatal("expected error for unsupported RETURNING")
	}
}

// --- Upsert error tests ---

func TestUpsertEmptyData(t *testing.T) {
	sqlDB, _ := sql.Open("sqlite", ":memory:")
	defer sqlDB.Close()

	qb := New(sqlDB, WithDialect(DialectSQLite))
	_, err := qb.Table("t").Upsert(map[string]interface{}{}, "id")
	if !errors.Is(err, ErrEmptyData) {
		t.Errorf("expected ErrEmptyData, got %v", err)
	}
}

func TestUpsertNoConflictColumns(t *testing.T) {
	sqlDB, _ := sql.Open("sqlite", ":memory:")
	defer sqlDB.Close()

	qb := New(sqlDB, WithDialect(DialectSQLite))
	_, err := qb.Table("t").Upsert(map[string]interface{}{"name": "test"})
	if err == nil {
		t.Error("expected error for no conflict columns")
	}
}

// --- Cross-dialect SQL generation test ---

func TestCrossDialectSelectSQL(t *testing.T) {
	dialects := []struct {
		name    string
		dialect Dialect
		expect  string
	}{
		{"mysql", DialectMySQL, "SELECT * FROM users WHERE id = ? AND name = ?"},
		{"postgres", DialectPostgres, "SELECT * FROM users WHERE id = $1 AND name = $2"},
		{"sqlite", DialectSQLite, "SELECT * FROM users WHERE id = ? AND name = ?"},
	}

	for _, tt := range dialects {
		t.Run(tt.name, func(t *testing.T) {
			query := "SELECT * FROM users WHERE id = ? AND name = ?"
			result := ReplacePlaceholders(query, tt.dialect)
			if result != tt.expect {
				t.Errorf("expected %s, got %s", tt.expect, result)
			}
		})
	}
}
