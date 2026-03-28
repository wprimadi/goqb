package goqb

import (
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

func phase8TestDB(t *testing.T) *DB {
	t.Helper()
	sqlDB, _ := sql.Open("sqlite", ":memory:")
	_, _ = sqlDB.Exec(`CREATE TABLE users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		email TEXT NOT NULL,
		active INTEGER NOT NULL DEFAULT 1
	)`)
	qb := New(sqlDB, WithDialect(DialectSQLite), WithDebug(true))
	_, _ = qb.Table("users").Insert(map[string]interface{}{"name": "Alice", "email": "alice@test.com", "active": 1})
	_, _ = qb.Table("users").Insert(map[string]interface{}{"name": "Bob", "email": "bob@test.com", "active": 0})
	return qb
}

// --- When tests ---

func TestWhenTrue(t *testing.T) {
	qb := phase8TestDB(t)
	defer qb.Close()

	type User struct {
		Name string `db:"name"`
	}
	var users []User
	_, err := qb.Table("users").When(true, func(b *Builder) *Builder {
		return b.Where("active = ?", 1)
	}).Get(&users)
	if err != nil {
		t.Fatalf("when true: %v", err)
	}
	if len(users) != 1 {
		t.Errorf("expected 1, got %d", len(users))
	}
}

func TestWhenFalse(t *testing.T) {
	qb := phase8TestDB(t)
	defer qb.Close()

	type User struct {
		Name string `db:"name"`
	}
	var users []User
	_, err := qb.Table("users").When(false, func(b *Builder) *Builder {
		return b.Where("active = ?", 1)
	}).Get(&users)
	if err != nil {
		t.Fatalf("when false: %v", err)
	}
	if len(users) != 2 {
		t.Errorf("expected 2 (no filter), got %d", len(users))
	}
}

// --- DryRun tests ---

func TestDryRun(t *testing.T) {
	qb := phase8TestDB(t)
	defer qb.Close()

	query, args := qb.Table("users").Where("active = ?", 1).DryRun()
	expected := "SELECT * FROM users WHERE active = ?"
	if query != expected {
		t.Errorf("expected %s, got %s", expected, query)
	}
	if len(args) != 1 {
		t.Errorf("expected 1 arg, got %d", len(args))
	}
}

// --- Explain tests ---

func TestExplain(t *testing.T) {
	qb := phase8TestDB(t)
	defer qb.Close()

	plan, err := qb.Table("users").Where("id = ?", 1).Explain()
	if err != nil {
		t.Fatalf("explain: %v", err)
	}
	if plan == "" {
		t.Error("expected non-empty explain plan")
	}
}

// --- FirstOrCreate tests ---

func TestFirstOrCreateFound(t *testing.T) {
	qb := phase8TestDB(t)
	defer qb.Close()

	type User struct {
		ID    int64  `db:"id"`
		Name  string `db:"name"`
		Email string `db:"email"`
	}
	var user User
	err := qb.Table("users").Where("email = ?", "alice@test.com").
		FirstOrCreate(&user, map[string]interface{}{"name": "Alice", "email": "alice@test.com"})
	if err != nil {
		t.Fatalf("first or create found: %v", err)
	}
	if user.Name != "Alice" {
		t.Errorf("expected Alice, got %s", user.Name)
	}

	// Should not have created a duplicate
	count, _ := qb.Table("users").Count()
	if count != 2 {
		t.Errorf("expected 2 (no new insert), got %d", count)
	}
}

func TestFirstOrCreateCreated(t *testing.T) {
	qb := phase8TestDB(t)
	defer qb.Close()

	type User struct {
		ID    int64  `db:"id"`
		Name  string `db:"name"`
		Email string `db:"email"`
	}
	var user User
	err := qb.Table("users").Where("email = ?", "charlie@test.com").
		FirstOrCreate(&user, map[string]interface{}{"name": "Charlie", "email": "charlie@test.com"})
	if err != nil {
		t.Fatalf("first or create created: %v", err)
	}
	if user.Name != "Charlie" {
		t.Errorf("expected Charlie, got %s", user.Name)
	}
	if user.ID == 0 {
		t.Error("expected non-zero ID from auto-increment")
	}

	count, _ := qb.Table("users").Count()
	if count != 3 {
		t.Errorf("expected 3, got %d", count)
	}
}

// --- FirstOrInit tests ---

func TestFirstOrInitFound(t *testing.T) {
	qb := phase8TestDB(t)
	defer qb.Close()

	type User struct {
		ID    int64  `db:"id"`
		Name  string `db:"name"`
		Email string `db:"email"`
	}
	var user User
	err := qb.Table("users").Where("email = ?", "alice@test.com").
		FirstOrInit(&user, map[string]interface{}{"name": "Default", "email": "default@test.com"})
	if err != nil {
		t.Fatalf("first or init found: %v", err)
	}
	if user.Name != "Alice" {
		t.Errorf("expected Alice (from DB), got %s", user.Name)
	}
}

func TestFirstOrInitNotFound(t *testing.T) {
	qb := phase8TestDB(t)
	defer qb.Close()

	type User struct {
		ID    int64  `db:"id"`
		Name  string `db:"name"`
		Email string `db:"email"`
	}
	var user User
	err := qb.Table("users").Where("email = ?", "nobody@test.com").
		FirstOrInit(&user, map[string]interface{}{"name": "Nobody", "email": "nobody@test.com"})
	if err != nil {
		t.Fatalf("first or init not found: %v", err)
	}
	if user.Name != "Nobody" {
		t.Errorf("expected Nobody (from defaults), got %s", user.Name)
	}

	// Should NOT have inserted
	count, _ := qb.Table("users").Count()
	if count != 2 {
		t.Errorf("expected 2 (no insert), got %d", count)
	}
}

// --- UnsafeRaw tests ---

func TestUnsafeRaw(t *testing.T) {
	qb := phase8TestDB(t)
	defer qb.Close()

	type User struct {
		Name string `db:"name"`
	}
	var users []User
	_, err := qb.UnsafeRaw("SELECT name FROM users ORDER BY id").Scan(&users)
	if err != nil {
		t.Fatalf("unsafe raw: %v", err)
	}
	if len(users) != 2 {
		t.Errorf("expected 2, got %d", len(users))
	}
}

func TestUnsafeRawExec(t *testing.T) {
	qb := phase8TestDB(t)
	defer qb.Close()

	result, err := qb.UnsafeRaw("UPDATE users SET active = ? WHERE id = ?", 0, 1).Exec()
	if err != nil {
		t.Fatalf("unsafe raw exec: %v", err)
	}
	affected := result.RowsAffected()
	if affected != 1 {
		t.Errorf("expected 1 affected, got %d", affected)
	}
}
