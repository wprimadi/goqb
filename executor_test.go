package goqb

import (
	"context"
	"database/sql"
	"errors"
	"testing"

	_ "modernc.org/sqlite"
)

// testDB creates an in-memory SQLite database with a test table.
func testDB(t *testing.T) *DB {
	t.Helper()
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		t.Fatalf("failed to open sqlite: %v", err)
	}

	_, err = sqlDB.Exec(`
		CREATE TABLE users (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT NOT NULL,
			email TEXT NOT NULL,
			active INTEGER NOT NULL DEFAULT 1,
			age INTEGER NOT NULL DEFAULT 0
		)
	`)
	if err != nil {
		t.Fatalf("failed to create table: %v", err)
	}

	return New(sqlDB, WithDebug(true))
}

type testUser struct {
	ID     int64  `db:"id"`
	Name   string `db:"name"`
	Email  string `db:"email"`
	Active int    `db:"active"`
	Age    int    `db:"age"`
}

func seedUsers(t *testing.T, qb *DB) {
	t.Helper()
	_, err := qb.Table("users").BulkInsert([]map[string]interface{}{
		{"name": "Alice", "email": "alice@example.com", "active": 1, "age": 25},
		{"name": "Bob", "email": "bob@example.com", "active": 1, "age": 30},
		{"name": "Charlie", "email": "charlie@example.com", "active": 0, "age": 17},
	})
	if err != nil {
		t.Fatalf("failed to seed users: %v", err)
	}
}

// --- INSERT tests ---

func TestExecutorInsert(t *testing.T) {
	qb := testDB(t)
	defer qb.Close()

	result, err := qb.Table("users").Insert(map[string]interface{}{
		"name":  "John",
		"email": "john@example.com",
	})
	if err != nil {
		t.Fatalf("insert error: %v", err)
	}

	id := result.LastInsertId()
	if id != 1 {
		t.Errorf("expected last insert id 1, got %d", id)
	}
}

func TestExecutorBulkInsert(t *testing.T) {
	qb := testDB(t)
	defer qb.Close()

	result, err := qb.Table("users").BulkInsert([]map[string]interface{}{
		{"name": "Alice", "email": "alice@example.com"},
		{"name": "Bob", "email": "bob@example.com"},
	})
	if err != nil {
		t.Fatalf("bulk insert error: %v", err)
	}

	rows := result.RowsAffected()
	if rows != 2 {
		t.Errorf("expected 2 rows affected, got %d", rows)
	}
}

// --- GET tests ---

func TestExecutorGet(t *testing.T) {
	qb := testDB(t)
	defer qb.Close()
	seedUsers(t, qb)

	var users []testUser
	_, err := qb.Table("users").Get(&users)
	if err != nil {
		t.Fatalf("get error: %v", err)
	}

	if len(users) != 3 {
		t.Fatalf("expected 3 users, got %d", len(users))
	}

	if users[0].Name != "Alice" {
		t.Errorf("expected first user Alice, got %s", users[0].Name)
	}
}

func TestExecutorGetWithWhere(t *testing.T) {
	qb := testDB(t)
	defer qb.Close()
	seedUsers(t, qb)

	var users []testUser
	_, err := qb.Table("users").Where("active = ?", 1).Get(&users)
	if err != nil {
		t.Fatalf("get error: %v", err)
	}

	if len(users) != 2 {
		t.Errorf("expected 2 active users, got %d", len(users))
	}
}

func TestExecutorGetWithSelectColumns(t *testing.T) {
	qb := testDB(t)
	defer qb.Close()
	seedUsers(t, qb)

	var users []testUser
	_, err := qb.Table("users").Select("id", "name").Get(&users)
	if err != nil {
		t.Fatalf("get error: %v", err)
	}

	if len(users) != 3 {
		t.Fatalf("expected 3 users, got %d", len(users))
	}
	// email should be zero value since not selected
	if users[0].Email != "" {
		t.Errorf("expected empty email when not selected, got %s", users[0].Email)
	}
}

func TestExecutorGetWithOrderBy(t *testing.T) {
	qb := testDB(t)
	defer qb.Close()
	seedUsers(t, qb)

	var users []testUser
	_, err := qb.Table("users").OrderBy("name", "DESC").Get(&users)
	if err != nil {
		t.Fatalf("get error: %v", err)
	}

	if users[0].Name != "Charlie" {
		t.Errorf("expected first user Charlie (DESC), got %s", users[0].Name)
	}
}

func TestExecutorGetWithLimitOffset(t *testing.T) {
	qb := testDB(t)
	defer qb.Close()
	seedUsers(t, qb)

	var users []testUser
	_, err := qb.Table("users").OrderBy("id", "ASC").Limit(1).Offset(1).Get(&users)
	if err != nil {
		t.Fatalf("get error: %v", err)
	}

	if len(users) != 1 {
		t.Fatalf("expected 1 user, got %d", len(users))
	}
	if users[0].Name != "Bob" {
		t.Errorf("expected Bob at offset 1, got %s", users[0].Name)
	}
}

func TestExecutorGetWithWhereIn(t *testing.T) {
	qb := testDB(t)
	defer qb.Close()
	seedUsers(t, qb)

	var users []testUser
	_, err := qb.Table("users").WhereIn("id", 1, 3).OrderBy("id", "ASC").Get(&users)
	if err != nil {
		t.Fatalf("get error: %v", err)
	}

	if len(users) != 2 {
		t.Fatalf("expected 2 users, got %d", len(users))
	}
}

func TestExecutorGetWithWhereNotIn(t *testing.T) {
	qb := testDB(t)
	defer qb.Close()
	seedUsers(t, qb)

	var users []testUser
	_, err := qb.Table("users").WhereNotIn("id", 1, 3).Get(&users)
	if err != nil {
		t.Fatalf("get error: %v", err)
	}

	if len(users) != 1 {
		t.Fatalf("expected 1 user, got %d", len(users))
	}
	if users[0].Name != "Bob" {
		t.Errorf("expected Bob, got %s", users[0].Name)
	}
}

// --- FIRST tests ---

func TestExecutorFirst(t *testing.T) {
	qb := testDB(t)
	defer qb.Close()
	seedUsers(t, qb)

	var user testUser
	_, err := qb.Table("users").Where("id = ?", 2).First(&user)
	if err != nil {
		t.Fatalf("first error: %v", err)
	}

	if user.Name != "Bob" {
		t.Errorf("expected Bob, got %s", user.Name)
	}
}

func TestExecutorFirstNoRows(t *testing.T) {
	qb := testDB(t)
	defer qb.Close()

	var user testUser
	_, err := qb.Table("users").Where("id = ?", 999).First(&user)
	if err != sql.ErrNoRows {
		t.Errorf("expected sql.ErrNoRows, got %v", err)
	}
}

// --- UPDATE tests ---

func TestExecutorUpdate(t *testing.T) {
	qb := testDB(t)
	defer qb.Close()
	seedUsers(t, qb)

	_, err := qb.Table("users").Where("id = ?", 1).Update(map[string]interface{}{
		"name":  "Alice Updated",
		"email": "alice-new@example.com",
	})
	if err != nil {
		t.Fatalf("update error: %v", err)
	}

	var user testUser
	_, err = qb.Table("users").Where("id = ?", 1).First(&user)
	if err != nil {
		t.Fatalf("get after update error: %v", err)
	}
	if user.Name != "Alice Updated" {
		t.Errorf("expected Alice Updated, got %s", user.Name)
	}
}

// --- DELETE tests ---

func TestExecutorDelete(t *testing.T) {
	qb := testDB(t)
	defer qb.Close()
	seedUsers(t, qb)

	result, err := qb.Table("users").Where("id = ?", 3).Delete()
	if err != nil {
		t.Fatalf("delete error: %v", err)
	}

	rows := result.RowsAffected()
	if rows != 1 {
		t.Errorf("expected 1 row affected, got %d", rows)
	}

	var users []testUser
	_, err = qb.Table("users").Get(&users)
	if err != nil {
		t.Fatalf("get error: %v", err)
	}
	if len(users) != 2 {
		t.Errorf("expected 2 users after delete, got %d", len(users))
	}
}

// --- Context tests ---

func TestExecutorWithContext(t *testing.T) {
	qb := testDB(t)
	defer qb.Close()
	seedUsers(t, qb)

	ctx := context.Background()
	var users []testUser
	_, err := qb.TableCtx(ctx, "users").Get(&users)
	if err != nil {
		t.Fatalf("get with context error: %v", err)
	}
	if len(users) != 3 {
		t.Errorf("expected 3 users, got %d", len(users))
	}
}

func TestExecutorCancelledContext(t *testing.T) {
	qb := testDB(t)
	defer qb.Close()
	seedUsers(t, qb)

	ctx, cancel := context.WithCancel(context.Background())
	cancel() // cancel immediately

	var users []testUser
	_, err := qb.TableCtx(ctx, "users").Get(&users)
	if err == nil {
		t.Error("expected error with cancelled context")
	}
}

// --- RAW query tests ---

func TestExecutorRawScan(t *testing.T) {
	qb := testDB(t)
	defer qb.Close()
	seedUsers(t, qb)

	var users []testUser
	_, err := qb.Raw("SELECT * FROM users WHERE active = ?", 1).Scan(&users)
	if err != nil {
		t.Fatalf("raw scan error: %v", err)
	}
	if len(users) != 2 {
		t.Errorf("expected 2 active users, got %d", len(users))
	}
}

func TestExecutorRawFirst(t *testing.T) {
	qb := testDB(t)
	defer qb.Close()
	seedUsers(t, qb)

	var user testUser
	_, err := qb.Raw("SELECT * FROM users WHERE id = ?", 1).First(&user)
	if err != nil {
		t.Fatalf("raw first error: %v", err)
	}
	if user.Name != "Alice" {
		t.Errorf("expected Alice, got %s", user.Name)
	}
}

func TestExecutorRawExec(t *testing.T) {
	qb := testDB(t)
	defer qb.Close()
	seedUsers(t, qb)

	result, err := qb.Raw("DELETE FROM users WHERE active = ?", 0).Exec()
	if err != nil {
		t.Fatalf("raw exec error: %v", err)
	}
	rows := result.RowsAffected()
	if rows != 1 {
		t.Errorf("expected 1 row affected, got %d", rows)
	}
}

func TestExecutorRawCtx(t *testing.T) {
	qb := testDB(t)
	defer qb.Close()
	seedUsers(t, qb)

	ctx := context.Background()
	var users []testUser
	_, err := qb.RawCtx(ctx, "SELECT * FROM users").Scan(&users)
	if err != nil {
		t.Fatalf("raw ctx error: %v", err)
	}
	if len(users) != 3 {
		t.Errorf("expected 3 users, got %d", len(users))
	}
}

// --- Debug mode test ---

func TestDebugMode(t *testing.T) {
	var logged bool
	mockLogger := &mockLog{callback: func(msg string, args ...interface{}) {
		logged = true
	}}

	sqlDB, _ := sql.Open("sqlite", ":memory:")
	defer sqlDB.Close()

	qb := New(sqlDB, WithDebug(true), WithLogger(mockLogger))

	_, _ = sqlDB.Exec("CREATE TABLE t (id INTEGER)")
	_, _ = qb.Table("t").Where("id = ?", 1).Get(&[]struct {
		ID int `db:"id"`
	}{})

	if !logged {
		t.Error("expected debug log to be called")
	}
}

// --- Log level test ---

func TestLogLevels(t *testing.T) {
	var debugCalled bool
	mockLogger := &mockLog{
		callback: func(msg string, args ...interface{}) {
			debugCalled = true
		},
	}

	sqlDB, _ := sql.Open("sqlite", ":memory:")
	defer sqlDB.Close()

	// Error level should NOT log debug
	qb := New(sqlDB, WithLogLevel(LogError), WithLogger(mockLogger))
	_, _ = sqlDB.Exec("CREATE TABLE t2 (id INTEGER)")
	_, _ = qb.Table("t2").Where("id = ?", 1).Get(&[]struct {
		ID int `db:"id"`
	}{})

	if debugCalled {
		t.Error("debug should not be called at LogError level")
	}
}

// --- Count test ---

func TestExecutorCount(t *testing.T) {
	qb := testDB(t)
	defer qb.Close()
	seedUsers(t, qb)

	count, err := qb.Table("users").Count()
	if err != nil {
		t.Fatalf("count error: %v", err)
	}
	if count != 3 {
		t.Errorf("expected 3, got %d", count)
	}
}

func TestExecutorCountWithWhere(t *testing.T) {
	qb := testDB(t)
	defer qb.Close()
	seedUsers(t, qb)

	count, err := qb.Table("users").Where("active = ?", 1).Count()
	if err != nil {
		t.Fatalf("count error: %v", err)
	}
	if count != 2 {
		t.Errorf("expected 2, got %d", count)
	}
}

// --- Exists test ---

func TestExecutorExists(t *testing.T) {
	qb := testDB(t)
	defer qb.Close()
	seedUsers(t, qb)

	exists, err := qb.Table("users").Where("name = ?", "Alice").Exists()
	if err != nil {
		t.Fatalf("exists error: %v", err)
	}
	if !exists {
		t.Error("expected Alice to exist")
	}

	exists, err = qb.Table("users").Where("name = ?", "Nobody").Exists()
	if err != nil {
		t.Fatalf("exists error: %v", err)
	}
	if exists {
		t.Error("expected Nobody to not exist")
	}
}

// --- Apply/Scope test ---

func TestExecutorApply(t *testing.T) {
	qb := testDB(t)
	defer qb.Close()
	seedUsers(t, qb)

	activeScope := func(b *Builder) *Builder {
		return b.Where("active = ?", 1)
	}
	orderScope := func(b *Builder) *Builder {
		return b.OrderBy("name", "ASC")
	}

	var users []testUser
	_, err := qb.Table("users").Apply(activeScope, orderScope).Get(&users)
	if err != nil {
		t.Fatalf("apply error: %v", err)
	}
	if len(users) != 2 {
		t.Fatalf("expected 2 users, got %d", len(users))
	}
	if users[0].Name != "Alice" {
		t.Errorf("expected Alice first (ASC), got %s", users[0].Name)
	}
}

// --- ToSQL test ---

func TestBuilderToSQL(t *testing.T) {
	qb := testDB(t)
	defer qb.Close()

	query, args := qb.Table("users").Where("active = ?", 1).Limit(10).ToSQL()
	expected := "SELECT * FROM users WHERE active = ? LIMIT 10"
	if query != expected {
		t.Errorf("expected %s, got %s", expected, query)
	}
	if len(args) != 1 {
		t.Errorf("expected 1 arg, got %d", len(args))
	}
}

// --- Pluck test ---

func TestExecutorPluck(t *testing.T) {
	qb := testDB(t)
	defer qb.Close()
	seedUsers(t, qb)

	var names []string
	err := qb.Table("users").OrderBy("name", "ASC").Pluck("name", &names)
	if err != nil {
		t.Fatalf("pluck error: %v", err)
	}
	if len(names) != 3 {
		t.Fatalf("expected 3 names, got %d", len(names))
	}
	if names[0] != "Alice" {
		t.Errorf("expected Alice, got %s", names[0])
	}
}

func TestExecutorPluckInt(t *testing.T) {
	qb := testDB(t)
	defer qb.Close()
	seedUsers(t, qb)

	var ids []int64
	err := qb.Table("users").OrderBy("id", "ASC").Pluck("id", &ids)
	if err != nil {
		t.Fatalf("pluck error: %v", err)
	}
	if len(ids) != 3 {
		t.Fatalf("expected 3 ids, got %d", len(ids))
	}
}

// --- QueryError test ---

func TestQueryErrorUnwrap(t *testing.T) {
	qb := testDB(t)
	defer qb.Close()

	// Insert with empty data should return ErrEmptyData
	_, err := qb.Table("users").Insert(map[string]interface{}{})
	if err == nil {
		t.Fatal("expected error")
	}
	if !errors.Is(err, ErrEmptyData) {
		t.Errorf("expected ErrEmptyData, got %v", err)
	}
}

func TestQueryErrorAsFromExec(t *testing.T) {
	qb := testDB(t)
	defer qb.Close()
	seedUsers(t, qb)

	// Query non-existent table to trigger QueryError
	var users []testUser
	_, err := qb.Table("nonexistent").Get(&users)
	if err == nil {
		t.Fatal("expected error")
	}

	var qErr *QueryError
	if !errors.As(err, &qErr) {
		t.Errorf("expected QueryError, got %T: %v", err, err)
	} else {
		if qErr.Op != "SELECT" {
			t.Errorf("expected op SELECT, got %s", qErr.Op)
		}
		if qErr.Table != "nonexistent" {
			t.Errorf("expected table nonexistent, got %s", qErr.Table)
		}
	}
}

// --- QueryResult introspection test ---

func TestQueryResultSQL(t *testing.T) {
	qb := testDB(t)
	defer qb.Close()
	seedUsers(t, qb)

	var user testUser
	result, err := qb.Table("users").Where("id = ?", 1).First(&user)
	if err != nil {
		t.Fatalf("first: %v", err)
	}
	if result.SQL() == "" {
		t.Error("expected non-empty SQL")
	}
	if len(result.Args()) != 1 {
		t.Errorf("expected 1 arg, got %d", len(result.Args()))
	}
	if result.Duration() <= 0 {
		t.Error("expected positive duration")
	}
}

func TestQueryResultInsert(t *testing.T) {
	qb := testDB(t)
	defer qb.Close()

	result, err := qb.Table("users").Insert(map[string]interface{}{
		"name": "QueryResultUser", "email": "qr@test.com",
	})
	if err != nil {
		t.Fatalf("insert: %v", err)
	}
	if result.LastInsertId() == 0 {
		t.Error("expected non-zero LastInsertId")
	}
	if result.RowsAffected() != 1 {
		t.Errorf("expected 1 row affected, got %d", result.RowsAffected())
	}
}

func TestWithDebugFalse(t *testing.T) {
	sqlDB, _ := sql.Open("sqlite", ":memory:")
	defer sqlDB.Close()

	qb := New(sqlDB, WithDebug(false))
	if qb.logLevel != LogSilent {
		t.Error("expected LogSilent when debug is false")
	}
}

func TestExecutorExec(t *testing.T) {
	qb := testDB(t)
	defer qb.Close()
	seedUsers(t, qb)

	_, err := qb.Table("users").Where("active = ?", 1).Exec()
	if err != nil {
		t.Fatalf("exec error: %v", err)
	}
}

func TestPluckFloat(t *testing.T) {
	sqlDB, _ := sql.Open("sqlite", ":memory:")
	defer sqlDB.Close()

	_, _ = sqlDB.Exec("CREATE TABLE scores (id INTEGER, val REAL)")
	_, _ = sqlDB.Exec("INSERT INTO scores VALUES (1, 9.5), (2, 8.3)")

	qb := New(sqlDB, WithDebug(true))
	var vals []float64
	err := qb.Table("scores").Pluck("val", &vals)
	if err != nil {
		t.Fatalf("pluck float error: %v", err)
	}
	if len(vals) != 2 {
		t.Errorf("expected 2 vals, got %d", len(vals))
	}
}

func TestPluckInvalidDest(t *testing.T) {
	qb := testDB(t)
	defer qb.Close()
	seedUsers(t, qb)

	var invalid []bool
	err := qb.Table("users").Pluck("name", &invalid)
	if !errors.Is(err, ErrInvalidDest) {
		t.Errorf("expected ErrInvalidDest, got %v", err)
	}
}

func TestPluckIntSlice(t *testing.T) {
	qb := testDB(t)
	defer qb.Close()
	seedUsers(t, qb)

	var ages []int
	err := qb.Table("users").Pluck("age", &ages)
	if err != nil {
		t.Fatalf("pluck int error: %v", err)
	}
	if len(ages) != 3 {
		t.Fatalf("expected 3 ages, got %d", len(ages))
	}
}

func TestWhereNotInEmpty(t *testing.T) {
	b := newBuilder(&DB{cache: &stmtCache{}}, nil).Table("users").WhereNotIn("id")
	query, args := b.buildSelect()
	if query != "SELECT * FROM users" {
		t.Errorf("expected no WHERE, got %s", query)
	}
	if len(args) != 0 {
		t.Errorf("expected 0 args, got %d", len(args))
	}
}

type mockLog struct {
	callback func(string, ...interface{})
	errorCb  func(string, ...interface{})
}

func (m *mockLog) Debug(msg string, args ...interface{}) {
	if m.callback != nil {
		m.callback(msg, args...)
	}
}

func (m *mockLog) Info(msg string, args ...interface{}) {
	if m.callback != nil {
		m.callback(msg, args...)
	}
}

func (m *mockLog) Warn(msg string, args ...interface{}) {
	if m.callback != nil {
		m.callback(msg, args...)
	}
}

func (m *mockLog) Error(msg string, args ...interface{}) {
	if m.errorCb != nil {
		m.errorCb(msg, args...)
	} else if m.callback != nil {
		m.callback(msg, args...)
	}
}

