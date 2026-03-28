package goqb

import (
	"context"
	"database/sql"
	"fmt"
	"sync"
)

// MockResult implements sql.Result for testing.
type MockResult struct {
	lastInsertID int64
	rowsAffected int64
}

// LastInsertId returns the mock last insert ID.
func (r MockResult) LastInsertId() (int64, error) { return r.lastInsertID, nil }

// RowsAffected returns the mock rows affected count.
func (r MockResult) RowsAffected() (int64, error) { return r.rowsAffected, nil }

// NewMockResult creates a MockResult with the given values.
func NewMockResult(lastID, affected int64) MockResult {
	return MockResult{lastInsertID: lastID, rowsAffected: affected}
}

// QueryLog records a single query execution for assertion.
type QueryLog struct {
	Query string
	Args  []interface{}
}

// MockDB is a test double for goqb that records all queries without a real database.
// Use this for unit tests where you don't need actual SQL execution.
//
// Example:
//
//	mock := goqb.NewMockDB()
//	qb := goqb.NewWithQuerier(mock, goqb.WithDialect(goqb.DialectMySQL))
//	qb.Table("users").Where("id = ?", 1).Get(&users)
//	if mock.QueryCount() != 1 { t.Error("expected 1 query") }
type MockDB struct {
	mu       sync.Mutex
	queries  []QueryLog
	execFn   func(query string, args []interface{}) (sql.Result, error)
	queryFn  func(query string, args []interface{}) (*sql.Rows, error)
	stmtFn   func(query string) (*sql.Stmt, error)
}

// NewMockDB creates a new MockDB with default behaviors.
// By default: ExecContext returns MockResult{1,1}, QueryContext and PrepareContext return errors.
func NewMockDB() *MockDB {
	return &MockDB{
		execFn: func(query string, args []interface{}) (sql.Result, error) {
			return NewMockResult(1, 1), nil
		},
	}
}

// OnExec sets the function called when ExecContext is invoked.
func (m *MockDB) OnExec(fn func(query string, args []interface{}) (sql.Result, error)) {
	m.mu.Lock()
	m.execFn = fn
	m.mu.Unlock()
}

// OnQuery sets the function called when QueryContext is invoked.
func (m *MockDB) OnQuery(fn func(query string, args []interface{}) (*sql.Rows, error)) {
	m.mu.Lock()
	m.queryFn = fn
	m.mu.Unlock()
}

// Queries returns all recorded query logs.
func (m *MockDB) Queries() []QueryLog {
	m.mu.Lock()
	defer m.mu.Unlock()
	copied := make([]QueryLog, len(m.queries))
	copy(copied, m.queries)
	return copied
}

// QueryCount returns the number of queries executed.
func (m *MockDB) QueryCount() int {
	m.mu.Lock()
	defer m.mu.Unlock()
	return len(m.queries)
}

// LastQuery returns the most recent query log, or empty if none.
func (m *MockDB) LastQuery() QueryLog {
	m.mu.Lock()
	defer m.mu.Unlock()
	if len(m.queries) == 0 {
		return QueryLog{}
	}
	return m.queries[len(m.queries)-1]
}

// Reset clears all recorded queries.
func (m *MockDB) Reset() {
	m.mu.Lock()
	m.queries = nil
	m.mu.Unlock()
}

func (m *MockDB) record(query string, args []interface{}) {
	m.mu.Lock()
	m.queries = append(m.queries, QueryLog{Query: query, Args: args})
	m.mu.Unlock()
}

// ExecContext records the query and delegates to execFn.
func (m *MockDB) ExecContext(_ context.Context, query string, args ...interface{}) (sql.Result, error) {
	m.record(query, args)
	if m.execFn != nil {
		return m.execFn(query, args)
	}
	return NewMockResult(0, 0), nil
}

// QueryContext records the query and delegates to queryFn.
func (m *MockDB) QueryContext(_ context.Context, query string, args ...interface{}) (*sql.Rows, error) {
	m.record(query, args)
	if m.queryFn != nil {
		return m.queryFn(query, args)
	}
	return nil, fmt.Errorf("goqb: MockDB.QueryContext not configured, use OnQuery() to set behavior")
}

// QueryRowContext records the query. Note: returns nil *sql.Row.
// For meaningful test results, use NewTestDB() with a real in-memory SQLite instead.
func (m *MockDB) QueryRowContext(_ context.Context, query string, args ...interface{}) *sql.Row {
	m.record(query, args)
	return nil
}

// PrepareContext records the query.
// Note: returns an error by default. For full prepared statement testing, use NewTestDB().
func (m *MockDB) PrepareContext(_ context.Context, query string) (*sql.Stmt, error) {
	m.record(query, nil)
	if m.stmtFn != nil {
		return m.stmtFn(query)
	}
	return nil, fmt.Errorf("goqb: MockDB.PrepareContext not configured")
}
