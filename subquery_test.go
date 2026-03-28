package goqb

import (
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

func TestWhereSubQuery(t *testing.T) {
	sqlDB, _ := sql.Open("sqlite", ":memory:")
	defer sqlDB.Close()

	_, _ = sqlDB.Exec(`CREATE TABLE users (id INTEGER PRIMARY KEY, name TEXT, active INTEGER)`)
	_, _ = sqlDB.Exec(`CREATE TABLE orders (id INTEGER PRIMARY KEY, user_id INTEGER, total INTEGER)`)

	qb := New(sqlDB, WithDialect(DialectSQLite), WithDebug(true))

	// Seed
	_, _ = qb.Table("users").Insert(map[string]interface{}{"id": 1, "name": "Alice", "active": 1})
	_, _ = qb.Table("users").Insert(map[string]interface{}{"id": 2, "name": "Bob", "active": 1})
	_, _ = qb.Table("users").Insert(map[string]interface{}{"id": 3, "name": "Charlie", "active": 0})

	_, _ = qb.Table("orders").Insert(map[string]interface{}{"id": 1, "user_id": 1, "total": 100})
	_, _ = qb.Table("orders").Insert(map[string]interface{}{"id": 2, "user_id": 1, "total": 200})

	// Subquery: users who have orders
	sub := NewSubQuery(
		newBuilder(qb, nil).Table("orders").Select("user_id"),
	)

	type User struct {
		ID   int64  `db:"id"`
		Name string `db:"name"`
	}
	var users []User
	_, err := qb.Table("users").
		WhereSubQuery("id", "IN", sub).
		OrderBy("id", "ASC").
		Get(&users)

	if err != nil {
		t.Fatalf("subquery error: %v", err)
	}
	if len(users) != 1 {
		t.Fatalf("expected 1 user with orders, got %d", len(users))
	}
	if users[0].Name != "Alice" {
		t.Errorf("expected Alice, got %s", users[0].Name)
	}
}

func TestWhereSubQuerySQL(t *testing.T) {
	sub := &SubQuery{query: "SELECT user_id FROM orders", args: nil}

	b := newBuilder(&DB{dialect: DialectMySQL, cache: &stmtCache{}}, nil).Table("users").
		WhereSubQuery("id", "IN", sub)

	query, _ := b.buildSelect()
	expected := "SELECT * FROM users WHERE id IN (SELECT user_id FROM orders)"
	if query != expected {
		t.Errorf("expected %s, got %s", expected, query)
	}
}

func TestWhereSubQueryNotIn(t *testing.T) {
	sub := &SubQuery{query: "SELECT user_id FROM banned", args: nil}

	b := newBuilder(&DB{dialect: DialectMySQL, cache: &stmtCache{}}, nil).Table("users").
		WhereSubQuery("id", "NOT IN", sub)

	query, _ := b.buildSelect()
	expected := "SELECT * FROM users WHERE id NOT IN (SELECT user_id FROM banned)"
	if query != expected {
		t.Errorf("expected %s, got %s", expected, query)
	}
}

func TestWhereSubQueryWithArgs(t *testing.T) {
	sub := &SubQuery{query: "SELECT user_id FROM orders WHERE total > ?", args: []interface{}{100}}

	b := newBuilder(&DB{dialect: DialectMySQL, cache: &stmtCache{}}, nil).Table("users").
		WhereSubQuery("id", "IN", sub).
		Where("active = ?", 1)

	query, args := b.buildSelect()
	expected := "SELECT * FROM users WHERE id IN (SELECT user_id FROM orders WHERE total > ?) AND active = ?"
	if query != expected {
		t.Errorf("expected %s, got %s", expected, query)
	}
	if len(args) != 2 {
		t.Errorf("expected 2 args, got %d", len(args))
	}
}

func TestFromSubQuerySQL(t *testing.T) {
	sub := &SubQuery{query: "SELECT user_id, COUNT(*) as cnt FROM orders GROUP BY user_id", args: nil}

	b := newBuilder(&DB{dialect: DialectMySQL, cache: &stmtCache{}}, nil)
	b.FromSubQuery(sub, "order_counts")
	b.Select("user_id", "cnt")

	query, _ := b.buildSelect()
	expected := "SELECT user_id, cnt FROM (SELECT user_id, COUNT(*) as cnt FROM orders GROUP BY user_id) AS order_counts"
	if query != expected {
		t.Errorf("expected %s, got %s", expected, query)
	}
}

func TestFromSubQueryWithArgs(t *testing.T) {
	sub := &SubQuery{query: "SELECT * FROM orders WHERE total > ?", args: []interface{}{50}}

	b := newBuilder(&DB{dialect: DialectMySQL, cache: &stmtCache{}}, nil)
	b.FromSubQuery(sub, "big_orders")

	query, args := b.buildSelect()
	if len(args) != 1 || args[0] != 50 {
		t.Errorf("expected args [50], got %v", args)
	}
	if query == "" {
		t.Error("expected non-empty query")
	}
}

func TestDefaultLoggerWarnInfo(t *testing.T) {
	l := defaultLogger{}
	// Just ensure they don't panic
	l.Warn("test %s", "warn")
	l.Info("test %s", "info")
}
