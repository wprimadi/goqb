package goqb

import (
	"testing"
)

func TestBuilderSelectAll(t *testing.T) {
	b := newBuilder(&DB{}, nil).Table("users")
	query, args := b.buildSelect()
	assertSQL(t, "SELECT * FROM users", query)
	assertArgs(t, 0, len(args))
}

func TestBuilderSelectColumns(t *testing.T) {
	b := newBuilder(&DB{}, nil).Table("users").Select("id", "name", "email")
	query, args := b.buildSelect()
	assertSQL(t, "SELECT id, name, email FROM users", query)
	assertArgs(t, 0, len(args))
}

func TestBuilderFromAlias(t *testing.T) {
	b := newBuilder(&DB{}, nil).From("orders")
	query, _ := b.buildSelect()
	assertSQL(t, "SELECT * FROM orders", query)
}

func TestBuilderWhere(t *testing.T) {
	b := newBuilder(&DB{}, nil).Table("users").Where("id = ?", 1)
	query, args := b.buildSelect()
	assertSQL(t, "SELECT * FROM users WHERE id = ?", query)
	assertArgs(t, 1, len(args))
	if args[0] != 1 {
		t.Errorf("expected arg 1, got %v", args[0])
	}
}

func TestBuilderMultipleWhere(t *testing.T) {
	b := newBuilder(&DB{}, nil).Table("users").
		Where("active = ?", true).
		Where("age > ?", 18)
	query, args := b.buildSelect()
	assertSQL(t, "SELECT * FROM users WHERE active = ? AND age > ?", query)
	assertArgs(t, 2, len(args))
}

func TestBuilderOrWhere(t *testing.T) {
	b := newBuilder(&DB{}, nil).Table("users").
		Where("role = ?", "admin").
		OrWhere("role = ?", "superadmin")
	query, args := b.buildSelect()
	assertSQL(t, "SELECT * FROM users WHERE role = ? OR role = ?", query)
	assertArgs(t, 2, len(args))
}

func TestBuilderWhereIn(t *testing.T) {
	b := newBuilder(&DB{}, nil).Table("users").WhereIn("id", 1, 2, 3)
	query, args := b.buildSelect()
	assertSQL(t, "SELECT * FROM users WHERE id IN (?, ?, ?)", query)
	assertArgs(t, 3, len(args))
}

func TestBuilderWhereInEmpty(t *testing.T) {
	b := newBuilder(&DB{}, nil).Table("users").WhereIn("id")
	query, args := b.buildSelect()
	assertSQL(t, "SELECT * FROM users", query)
	assertArgs(t, 0, len(args))
}

func TestBuilderWhereNotIn(t *testing.T) {
	b := newBuilder(&DB{}, nil).Table("users").WhereNotIn("status", "banned", "suspended")
	query, args := b.buildSelect()
	assertSQL(t, "SELECT * FROM users WHERE status NOT IN (?, ?)", query)
	assertArgs(t, 2, len(args))
}

func TestBuilderOrderBy(t *testing.T) {
	b := newBuilder(&DB{}, nil).Table("users").OrderBy("name", "ASC")
	query, _ := b.buildSelect()
	assertSQL(t, "SELECT * FROM users ORDER BY name ASC", query)
}

func TestBuilderOrderByDesc(t *testing.T) {
	b := newBuilder(&DB{}, nil).Table("users").OrderBy("created_at", "DESC")
	query, _ := b.buildSelect()
	assertSQL(t, "SELECT * FROM users ORDER BY created_at DESC", query)
}

func TestBuilderOrderByDefaultASC(t *testing.T) {
	b := newBuilder(&DB{}, nil).Table("users").OrderBy("id", "invalid")
	query, _ := b.buildSelect()
	assertSQL(t, "SELECT * FROM users ORDER BY id ASC", query)
}

func TestBuilderMultipleOrderBy(t *testing.T) {
	b := newBuilder(&DB{}, nil).Table("users").
		OrderBy("last_name", "ASC").
		OrderBy("first_name", "ASC")
	query, _ := b.buildSelect()
	assertSQL(t, "SELECT * FROM users ORDER BY last_name ASC, first_name ASC", query)
}

func TestBuilderGroupBy(t *testing.T) {
	b := newBuilder(&DB{}, nil).Table("orders").
		Select("status", "COUNT(*) as count").
		GroupBy("status")
	query, _ := b.buildSelect()
	assertSQL(t, "SELECT status, COUNT(*) as count FROM orders GROUP BY status", query)
}

func TestBuilderLimit(t *testing.T) {
	b := newBuilder(&DB{}, nil).Table("users").Limit(10)
	query, _ := b.buildSelect()
	assertSQL(t, "SELECT * FROM users LIMIT 10", query)
}

func TestBuilderOffset(t *testing.T) {
	b := newBuilder(&DB{}, nil).Table("users").Limit(10).Offset(20)
	query, _ := b.buildSelect()
	assertSQL(t, "SELECT * FROM users LIMIT 10 OFFSET 20", query)
}

func TestBuilderComplexQuery(t *testing.T) {
	b := newBuilder(&DB{}, nil).Table("users").
		Select("id", "name", "email").
		Where("active = ?", true).
		Where("age >= ?", 18).
		OrWhere("role = ?", "admin").
		OrderBy("name", "ASC").
		GroupBy("department").
		Limit(25).
		Offset(50)
	query, args := b.buildSelect()
	expected := "SELECT id, name, email FROM users WHERE active = ? AND age >= ? OR role = ? GROUP BY department ORDER BY name ASC LIMIT 25 OFFSET 50"
	assertSQL(t, expected, query)
	assertArgs(t, 3, len(args))
}

// --- INSERT tests ---

func TestBuilderInsert(t *testing.T) {
	b := newBuilder(&DB{}, nil).Table("users")
	query, args, err := b.buildInsert(map[string]interface{}{
		"name":  "John",
		"email": "john@example.com",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	// columns are sorted alphabetically
	assertSQL(t, "INSERT INTO users (email, name) VALUES (?, ?)", query)
	assertArgs(t, 2, len(args))
}

func TestBuilderInsertEmpty(t *testing.T) {
	b := newBuilder(&DB{}, nil).Table("users")
	_, _, err := b.buildInsert(map[string]interface{}{})
	if err == nil {
		t.Error("expected error for empty insert data")
	}
}

func TestBuilderInsertUnsafeColumn(t *testing.T) {
	b := newBuilder(&DB{}, nil).Table("users")
	_, _, err := b.buildInsert(map[string]interface{}{
		"name; DROP TABLE users--": "evil",
	})
	if err == nil {
		t.Error("expected error for unsafe column name")
	}
}

// --- BULK INSERT tests ---

func TestBuilderBulkInsert(t *testing.T) {
	b := newBuilder(&DB{}, nil).Table("users")
	query, args, err := b.buildBulkInsert([]map[string]interface{}{
		{"name": "Alice", "email": "alice@example.com"},
		{"name": "Bob", "email": "bob@example.com"},
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	assertSQL(t, "INSERT INTO users (email, name) VALUES (?, ?), (?, ?)", query)
	assertArgs(t, 4, len(args))
}

func TestBuilderBulkInsertEmpty(t *testing.T) {
	b := newBuilder(&DB{}, nil).Table("users")
	_, _, err := b.buildBulkInsert([]map[string]interface{}{})
	if err == nil {
		t.Error("expected error for empty bulk insert data")
	}
}

// --- UPDATE tests ---

func TestBuilderUpdate(t *testing.T) {
	b := newBuilder(&DB{}, nil).Table("users").Where("id = ?", 1)
	query, args, err := b.buildUpdate(map[string]interface{}{
		"name":  "Jane",
		"email": "jane@example.com",
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	assertSQL(t, "UPDATE users SET email = ?, name = ? WHERE id = ?", query)
	assertArgs(t, 3, len(args))
}

func TestBuilderUpdateNoWhere(t *testing.T) {
	b := newBuilder(&DB{}, nil).Table("users")
	query, args, err := b.buildUpdate(map[string]interface{}{
		"active": false,
	})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	assertSQL(t, "UPDATE users SET active = ?", query)
	assertArgs(t, 1, len(args))
}

func TestBuilderUpdateEmpty(t *testing.T) {
	b := newBuilder(&DB{}, nil).Table("users")
	_, _, err := b.buildUpdate(map[string]interface{}{})
	if err == nil {
		t.Error("expected error for empty update data")
	}
}

func TestBuilderUpdateUnsafeColumn(t *testing.T) {
	b := newBuilder(&DB{}, nil).Table("users")
	_, _, err := b.buildUpdate(map[string]interface{}{
		"name = ''; DROP TABLE users; --": "evil",
	})
	if err == nil {
		t.Error("expected error for unsafe column name in update")
	}
}

// --- DELETE tests ---

func TestBuilderDelete(t *testing.T) {
	b := newBuilder(&DB{}, nil).Table("users").Where("id = ?", 1)
	query, args := b.buildDelete()
	assertSQL(t, "DELETE FROM users WHERE id = ?", query)
	assertArgs(t, 1, len(args))
}

func TestBuilderDeleteNoWhere(t *testing.T) {
	b := newBuilder(&DB{}, nil).Table("users")
	query, args := b.buildDelete()
	assertSQL(t, "DELETE FROM users", query)
	assertArgs(t, 0, len(args))
}

func TestBuilderDeleteWithOrWhere(t *testing.T) {
	b := newBuilder(&DB{}, nil).Table("logs").
		Where("level = ?", "error").
		OrWhere("level = ?", "fatal")
	query, args := b.buildDelete()
	assertSQL(t, "DELETE FROM logs WHERE level = ? OR level = ?", query)
	assertArgs(t, 2, len(args))
}

// --- SQL Injection Prevention ---

func TestSQLInjectionWhereValue(t *testing.T) {
	b := newBuilder(&DB{}, nil).Table("users").
		Where("name = ?", "'; DROP TABLE users; --")
	_, args := b.buildSelect()
	// Value is parameterized, not concatenated
	if args[0] != "'; DROP TABLE users; --" {
		t.Error("malicious value should be safely parameterized")
	}
}

func TestSQLInjectionColumnName(t *testing.T) {
	b := newBuilder(&DB{}, nil).Table("users")
	_, _, err := b.buildInsert(map[string]interface{}{
		"id; DROP TABLE users": 1,
	})
	if err == nil {
		t.Error("expected error for SQL injection in column name")
	}
}

// --- Helpers ---

func assertSQL(t *testing.T, expected, got string) {
	t.Helper()
	if expected != got {
		t.Errorf("\nexpected: %s\n     got: %s", expected, got)
	}
}

func assertArgs(t *testing.T, expected, got int) {
	t.Helper()
	if expected != got {
		t.Errorf("expected %d args, got %d", expected, got)
	}
}
