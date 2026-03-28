package goqb

import (
	"database/sql"
	"errors"
	"fmt"
)

// Sentinel errors for common goqb error conditions.
var (
	// ErrNoTable is returned when a query is built without specifying a table.
	ErrNoTable = errors.New("goqb: table name is required")

	// ErrEmptyData is returned when insert/update is called with empty data.
	ErrEmptyData = errors.New("goqb: data cannot be empty")

	// ErrUnsafeIdentifier is returned when a column/table name fails safety validation.
	ErrUnsafeIdentifier = errors.New("goqb: unsafe identifier")

	// ErrInvalidDest is returned when the scan destination type is incorrect.
	ErrInvalidDest = errors.New("goqb: invalid destination type")

	// ErrNotFound is returned when a record is not found. Alias for sql.ErrNoRows.
	ErrNotFound = sql.ErrNoRows

	// ErrDuplicateKey is returned when an insert/update violates a unique constraint.
	ErrDuplicateKey = errors.New("goqb: duplicate key")
)

// QueryError provides structured error context for query operations.
type QueryError struct {
	// Op is the operation that failed (e.g., "SELECT", "INSERT", "UPDATE", "DELETE").
	Op string
	// Table is the target table name.
	Table string
	// Query is the SQL query that was attempted (may be empty for build errors).
	Query string
	// Err is the underlying error.
	Err error
}

// Error returns a human-readable error message.
func (e *QueryError) Error() string {
	if e.Query != "" {
		return fmt.Sprintf("goqb: [%s] %s: %v (query: %s)", e.Op, e.Table, e.Err, e.Query)
	}
	return fmt.Sprintf("goqb: [%s] %s: %v", e.Op, e.Table, e.Err)
}

// Unwrap returns the underlying error for errors.Is/As compatibility.
func (e *QueryError) Unwrap() error {
	return e.Err
}

// newQueryError creates a QueryError with the given fields.
func newQueryError(op, table, query string, err error) *QueryError {
	return &QueryError{
		Op:    op,
		Table: table,
		Query: query,
		Err:   err,
	}
}
