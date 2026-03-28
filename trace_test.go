package goqb

import (
	"context"
	"database/sql"
	"sync"
	"testing"
	"time"
)

func TestTraceFuncCalledOnGet(t *testing.T) {
	qb := NewTestDB(t)
	defer qb.Close()

	qb.DB().Exec("CREATE TABLE trace_users (id INTEGER PRIMARY KEY, name TEXT)")
	qb.DB().Exec("INSERT INTO trace_users (name) VALUES ('Alice')")

	var mu sync.Mutex
	var traces []TraceInfo

	qb.traceFn = func(_ context.Context, info TraceInfo) {
		mu.Lock()
		traces = append(traces, info)
		mu.Unlock()
	}

	type User struct {
		ID   int    `db:"id"`
		Name string `db:"name"`
	}

	var users []User
	_, err := qb.Table("trace_users").Get(&users)
	if err != nil {
		t.Fatalf("Get failed: %v", err)
	}

	mu.Lock()
	defer mu.Unlock()

	if len(traces) != 1 {
		t.Fatalf("expected 1 trace, got %d", len(traces))
	}
	ti := traces[0]
	if ti.Operation != "SELECT" {
		t.Errorf("expected SELECT, got %s", ti.Operation)
	}
	if ti.Table != "trace_users" {
		t.Errorf("expected trace_users, got %s", ti.Table)
	}
	if ti.Duration <= 0 {
		t.Errorf("expected positive duration, got %s", ti.Duration)
	}
	if ti.Error != nil {
		t.Errorf("expected nil error, got %v", ti.Error)
	}
}

func TestTraceFuncCalledOnInsert(t *testing.T) {
	qb := NewTestDB(t)
	defer qb.Close()

	qb.DB().Exec("CREATE TABLE trace_items (id INTEGER PRIMARY KEY, val TEXT)")

	var lastTrace TraceInfo
	qb.traceFn = func(_ context.Context, info TraceInfo) {
		lastTrace = info
	}

	_, err := qb.Table("trace_items").Insert(map[string]interface{}{
		"val": "test",
	})
	if err != nil {
		t.Fatalf("Insert failed: %v", err)
	}

	if lastTrace.Operation != "INSERT" {
		t.Errorf("expected INSERT, got %s", lastTrace.Operation)
	}
	if lastTrace.Table != "trace_items" {
		t.Errorf("expected trace_items, got %s", lastTrace.Table)
	}
}

func TestTraceFuncCalledOnDelete(t *testing.T) {
	qb := NewTestDB(t)
	defer qb.Close()

	qb.DB().Exec("CREATE TABLE trace_del (id INTEGER PRIMARY KEY, val TEXT)")
	qb.DB().Exec("INSERT INTO trace_del (val) VALUES ('test')")

	var lastTrace TraceInfo
	qb.traceFn = func(_ context.Context, info TraceInfo) {
		lastTrace = info
	}

	_, err := qb.Table("trace_del").Where("id = ?", 1).Delete()
	if err != nil {
		t.Fatalf("Delete failed: %v", err)
	}

	if lastTrace.Operation != "DELETE" {
		t.Errorf("expected DELETE, got %s", lastTrace.Operation)
	}
}

func TestWithTraceFuncOption(t *testing.T) {
	qb := NewTestDB(t)
	defer qb.Close()

	called := false
	opt := WithTraceFunc(func(_ context.Context, _ TraceInfo) {
		called = true
	})
	opt(qb)

	qb.DB().Exec("CREATE TABLE trace_opt (id INTEGER PRIMARY KEY)")

	qb.Table("trace_opt").Get(&[]struct {
		ID int `db:"id"`
	}{})

	if !called {
		t.Error("TraceFunc not called")
	}
}

func TestMockDBQueryRecording(t *testing.T) {
	mock := NewMockDB()

	if mock.QueryCount() != 0 {
		t.Fatalf("expected 0 queries, got %d", mock.QueryCount())
	}

	mock.ExecContext(context.Background(), "INSERT INTO users (name) VALUES (?)", "Alice")
	mock.ExecContext(context.Background(), "UPDATE users SET name = ? WHERE id = ?", "Bob", 1)

	if mock.QueryCount() != 2 {
		t.Fatalf("expected 2 queries, got %d", mock.QueryCount())
	}

	last := mock.LastQuery()
	if last.Query != "UPDATE users SET name = ? WHERE id = ?" {
		t.Errorf("unexpected last query: %s", last.Query)
	}

	all := mock.Queries()
	if len(all) != 2 {
		t.Errorf("expected 2 queries in log, got %d", len(all))
	}
	if all[0].Query != "INSERT INTO users (name) VALUES (?)" {
		t.Errorf("unexpected first query: %s", all[0].Query)
	}
}

func TestMockDBReset(t *testing.T) {
	mock := NewMockDB()
	mock.ExecContext(context.Background(), "SELECT 1")
	mock.Reset()

	if mock.QueryCount() != 0 {
		t.Errorf("expected 0 after reset, got %d", mock.QueryCount())
	}

	last := mock.LastQuery()
	if last.Query != "" {
		t.Errorf("expected empty last query after reset, got %s", last.Query)
	}
}

func TestMockDBCustomExec(t *testing.T) {
	mock := NewMockDB()
	mock.OnExec(func(query string, args []interface{}) (sql.Result, error) {
		return NewMockResult(42, 1), nil
	})

	result, err := mock.ExecContext(context.Background(), "INSERT INTO test (val) VALUES (?)", "x")
	if err != nil {
		t.Fatalf("ExecContext failed: %v", err)
	}

	id, _ := result.LastInsertId()
	if id != 42 {
		t.Errorf("expected LastInsertId 42, got %d", id)
	}
}

func TestQuerierInterface(t *testing.T) {
	// Verify MockDB satisfies Querier interface at compile time
	var _ Querier = (*MockDB)(nil)
	_ = time.Now() // prevent unused import
}
