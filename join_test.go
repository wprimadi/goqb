package goqb

import (
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

// --- SQL generation tests ---

func TestJoinSQL(t *testing.T) {
	b := newBuilder(&DB{dialect: DialectMySQL, cache: &stmtCache{}}, nil).Table("users").
		Join("orders", "orders.user_id = users.id")
	query, _ := b.buildSelect()
	expected := "SELECT * FROM users INNER JOIN orders ON orders.user_id = users.id"
	if query != expected {
		t.Errorf("expected %s, got %s", expected, query)
	}
}

func TestLeftJoinSQL(t *testing.T) {
	b := newBuilder(&DB{dialect: DialectMySQL}, nil).Table("users").
		LeftJoin("orders", "orders.user_id = users.id")
	query, _ := b.buildSelect()
	expected := "SELECT * FROM users LEFT JOIN orders ON orders.user_id = users.id"
	if query != expected {
		t.Errorf("expected %s, got %s", expected, query)
	}
}

func TestRightJoinSQL(t *testing.T) {
	b := newBuilder(&DB{dialect: DialectMySQL}, nil).Table("users").
		RightJoin("orders", "orders.user_id = users.id")
	query, _ := b.buildSelect()
	expected := "SELECT * FROM users RIGHT JOIN orders ON orders.user_id = users.id"
	if query != expected {
		t.Errorf("expected %s, got %s", expected, query)
	}
}

func TestCrossJoinSQL(t *testing.T) {
	b := newBuilder(&DB{dialect: DialectMySQL}, nil).Table("users").
		CrossJoin("roles")
	query, _ := b.buildSelect()
	expected := "SELECT * FROM users CROSS JOIN roles"
	if query != expected {
		t.Errorf("expected %s, got %s", expected, query)
	}
}

func TestMultipleJoinSQL(t *testing.T) {
	b := newBuilder(&DB{dialect: DialectMySQL}, nil).Table("users").
		Join("orders", "orders.user_id = users.id").
		LeftJoin("payments", "payments.order_id = orders.id")
	query, _ := b.buildSelect()
	expected := "SELECT * FROM users INNER JOIN orders ON orders.user_id = users.id LEFT JOIN payments ON payments.order_id = orders.id"
	if query != expected {
		t.Errorf("expected %s, got %s", expected, query)
	}
}

func TestJoinWithWhereSQL(t *testing.T) {
	b := newBuilder(&DB{dialect: DialectMySQL}, nil).Table("users").
		Select("users.name", "orders.total").
		Join("orders", "orders.user_id = users.id").
		Where("orders.total > ?", 100)
	query, args := b.buildSelect()
	expected := "SELECT users.name, orders.total FROM users INNER JOIN orders ON orders.user_id = users.id WHERE orders.total > ?"
	if query != expected {
		t.Errorf("expected %s, got %s", expected, query)
	}
	if len(args) != 1 {
		t.Errorf("expected 1 arg, got %d", len(args))
	}
}

func TestHavingSQL(t *testing.T) {
	b := newBuilder(&DB{dialect: DialectMySQL}, nil).Table("orders").
		Select("user_id", "SUM(total) as total_sum").
		GroupBy("user_id").
		Having("SUM(total) > ?", 500)
	query, args := b.buildSelect()
	expected := "SELECT user_id, SUM(total) as total_sum FROM orders GROUP BY user_id HAVING SUM(total) > ?"
	if query != expected {
		t.Errorf("expected %s, got %s", expected, query)
	}
	if len(args) != 1 {
		t.Errorf("expected 1 arg, got %d", len(args))
	}
}

// --- Integration test with SQLite ---

func TestJoinIntegration(t *testing.T) {
	sqlDB, _ := sql.Open("sqlite", ":memory:")
	defer sqlDB.Close()

	// Create tables
	_, _ = sqlDB.Exec(`CREATE TABLE users (id INTEGER PRIMARY KEY, name TEXT)`)
	_, _ = sqlDB.Exec(`CREATE TABLE orders (id INTEGER PRIMARY KEY, user_id INTEGER, total INTEGER)`)

	qb := New(sqlDB, WithDialect(DialectSQLite), WithDebug(true))

	// Seed
	_, _ = qb.Table("users").Insert(map[string]interface{}{"id": 1, "name": "Alice"})
	_, _ = qb.Table("users").Insert(map[string]interface{}{"id": 2, "name": "Bob"})
	_, _ = qb.Table("orders").Insert(map[string]interface{}{"id": 1, "user_id": 1, "total": 100})
	_, _ = qb.Table("orders").Insert(map[string]interface{}{"id": 2, "user_id": 1, "total": 200})
	_, _ = qb.Table("orders").Insert(map[string]interface{}{"id": 3, "user_id": 2, "total": 50})

	// Join query
	type UserOrder struct {
		Name  string `db:"name"`
		Total int    `db:"total"`
	}

	var results []UserOrder
	_, err := qb.Table("users").
		Select("users.name", "orders.total").
		Join("orders", "orders.user_id = users.id").
		Where("orders.total > ?", 50).
		OrderBy("orders.total", "ASC").
		Get(&results)

	if err != nil {
		t.Fatalf("join query error: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("expected 2 results, got %d", len(results))
	}
	if results[0].Name != "Alice" || results[0].Total != 100 {
		t.Errorf("unexpected first result: %+v", results[0])
	}
}

func TestLeftJoinIntegration(t *testing.T) {
	sqlDB, _ := sql.Open("sqlite", ":memory:")
	defer sqlDB.Close()

	_, _ = sqlDB.Exec(`CREATE TABLE users (id INTEGER PRIMARY KEY, name TEXT)`)
	_, _ = sqlDB.Exec(`CREATE TABLE orders (id INTEGER PRIMARY KEY, user_id INTEGER, total INTEGER)`)

	qb := New(sqlDB, WithDialect(DialectSQLite), WithDebug(true))

	_, _ = qb.Table("users").Insert(map[string]interface{}{"id": 1, "name": "Alice"})
	_, _ = qb.Table("users").Insert(map[string]interface{}{"id": 2, "name": "Bob"})
	_, _ = qb.Table("orders").Insert(map[string]interface{}{"id": 1, "user_id": 1, "total": 100})
	// Bob has no orders

	type UserOrder struct {
		Name  string  `db:"name"`
		Total *int    `db:"total"` // nullable for LEFT JOIN
	}

	var results []UserOrder
	_, err := qb.Table("users").
		Select("users.name", "orders.total").
		LeftJoin("orders", "orders.user_id = users.id").
		OrderBy("users.name", "ASC").
		Get(&results)

	if err != nil {
		t.Fatalf("left join error: %v", err)
	}
	if len(results) != 2 {
		t.Fatalf("expected 2, got %d", len(results))
	}
	// Bob should have nil total
	if results[1].Name != "Bob" || results[1].Total != nil {
		t.Errorf("expected Bob with nil total, got %+v", results[1])
	}
}

func TestJoinWithArgs(t *testing.T) {
	b := newBuilder(&DB{dialect: DialectMySQL}, nil).Table("users").
		Join("orders", "orders.user_id = users.id AND orders.status = ?", "active")
	query, args := b.buildSelect()
	expected := "SELECT * FROM users INNER JOIN orders ON orders.user_id = users.id AND orders.status = ?"
	if query != expected {
		t.Errorf("expected %s, got %s", expected, query)
	}
	if len(args) != 1 || args[0] != "active" {
		t.Errorf("expected args [active], got %v", args)
	}
}
