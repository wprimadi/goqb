package goqb

import (
	"database/sql"
	"testing"
)

// NewTestDB creates an in-memory SQLite database for testing.
// The caller should defer qb.Close().
// Requires modernc.org/sqlite driver to be imported in the test file.
func NewTestDB(t testing.TB) *DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", "file::memory:?cache=shared")
	if err != nil {
		t.Fatalf("goqb: NewTestDB: %v", err)
	}
	return New(sqlDB, WithDialect(DialectSQLite), WithDebug(true))
}

// TestTransaction runs fn within a transaction that is always rolled back.
// This enables test isolation without leaving data in the database.
//
// Example:
//
//	TestTransaction(t, qb, func(tx *Tx) {
//	    tx.Table("users").Insert(map[string]interface{}{"name": "Test"})
//	    // data is visible within this fn but rolled back after
//	})
func TestTransaction(t testing.TB, qb *DB, fn func(tx *Tx)) {
	t.Helper()
	tx, err := qb.Begin()
	if err != nil {
		t.Fatalf("goqb: TestTransaction begin: %v", err)
	}
	defer func() {
		_ = tx.Rollback() // always rollback
	}()
	fn(tx)
}
