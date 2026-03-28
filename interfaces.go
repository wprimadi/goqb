package goqb

import (
	"context"
	"database/sql"
)

// Querier defines the minimal database interface used by goqb.
// Both *sql.DB and *sql.Tx satisfy this interface.
// Implement this interface to create mock databases for testing.
type Querier interface {
	ExecContext(ctx context.Context, query string, args ...interface{}) (sql.Result, error)
	QueryContext(ctx context.Context, query string, args ...interface{}) (*sql.Rows, error)
	QueryRowContext(ctx context.Context, query string, args ...interface{}) *sql.Row
	PrepareContext(ctx context.Context, query string) (*sql.Stmt, error)
}

// Ensure *sql.DB satisfies Querier at compile time.
var _ Querier = (*sql.DB)(nil)
