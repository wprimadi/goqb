package goqb

import (
	"database/sql"
	"testing"

	_ "modernc.org/sqlite"
)

// --- ScanFunc / GetWithScanner tests ---

func TestGetWithScanner(t *testing.T) {
	sqlDB, _ := sql.Open("sqlite", ":memory:")
	defer sqlDB.Close()

	_, _ = sqlDB.Exec("CREATE TABLE users (id INTEGER PRIMARY KEY, name TEXT, email TEXT)")
	qb := New(sqlDB, WithDialect(DialectSQLite))

	_, _ = qb.Table("users").Insert(map[string]interface{}{"id": 1, "name": "Alice", "email": "a@test.com"})
	_, _ = qb.Table("users").Insert(map[string]interface{}{"id": 2, "name": "Bob", "email": "b@test.com"})

	type User struct {
		ID    int64  `db:"id"`
		Name  string `db:"name"`
		Email string `db:"email"`
	}

	// Define a custom scan function (simulating generated code)
	scanUsers := func(rows *sql.Rows, dest interface{}) error {
		users := dest.(*[]User)
		for rows.Next() {
			var u User
			if err := rows.Scan(&u.ID, &u.Name, &u.Email); err != nil {
				return err
			}
			*users = append(*users, u)
		}
		return rows.Err()
	}

	var users []User
	_, err := qb.Table("users").Select("id", "name", "email").OrderBy("id", "ASC").GetWithScanner(ScanFunc(scanUsers), &users)
	if err != nil {
		t.Fatalf("GetWithScanner: %v", err)
	}
	if len(users) != 2 {
		t.Fatalf("expected 2 users, got %d", len(users))
	}
	if users[0].Name != "Alice" {
		t.Errorf("expected Alice, got %s", users[0].Name)
	}
}

func TestFirstWithScanner(t *testing.T) {
	sqlDB, _ := sql.Open("sqlite", ":memory:")
	defer sqlDB.Close()

	_, _ = sqlDB.Exec("CREATE TABLE users (id INTEGER PRIMARY KEY, name TEXT, email TEXT)")
	qb := New(sqlDB, WithDialect(DialectSQLite))

	_, _ = qb.Table("users").Insert(map[string]interface{}{"id": 1, "name": "Alice", "email": "a@test.com"})

	type User struct {
		ID    int64  `db:"id"`
		Name  string `db:"name"`
		Email string `db:"email"`
	}

	scanUser := func(rows *sql.Rows, dest interface{}) error {
		u := dest.(*User)
		return rows.Scan(&u.ID, &u.Name, &u.Email)
	}

	var user User
	_, err := qb.Table("users").Select("id", "name", "email").FirstWithScanner(ScanRowFunc(scanUser), &user)
	if err != nil {
		t.Fatalf("FirstWithScanner: %v", err)
	}
	if user.Name != "Alice" {
		t.Errorf("expected Alice, got %s", user.Name)
	}
}

func TestFirstWithScannerNoRows(t *testing.T) {
	sqlDB, _ := sql.Open("sqlite", ":memory:")
	defer sqlDB.Close()

	_, _ = sqlDB.Exec("CREATE TABLE users (id INTEGER PRIMARY KEY, name TEXT)")
	qb := New(sqlDB, WithDialect(DialectSQLite))

	scanUser := func(rows *sql.Rows, dest interface{}) error {
		return nil
	}

	var user struct {
		ID   int64  `db:"id"`
		Name string `db:"name"`
	}
	_, err := qb.Table("users").Select("id", "name").FirstWithScanner(ScanRowFunc(scanUser), &user)
	if err != sql.ErrNoRows {
		t.Errorf("expected sql.ErrNoRows, got %v", err)
	}
}

// --- scanRowsFast tests ---

func TestScanRowsFast(t *testing.T) {
	sqlDB, _ := sql.Open("sqlite", ":memory:")
	defer sqlDB.Close()

	_, _ = sqlDB.Exec("CREATE TABLE users (id INTEGER PRIMARY KEY, name TEXT, email TEXT)")
	_, _ = sqlDB.Exec("INSERT INTO users VALUES (1, 'Alice', 'a@t.com')")
	_, _ = sqlDB.Exec("INSERT INTO users VALUES (2, 'Bob', 'b@t.com')")

	rows, _ := sqlDB.Query("SELECT id, name, email FROM users ORDER BY id")
	defer rows.Close()

	type User struct {
		ID    int64  `db:"id"`
		Name  string `db:"name"`
		Email string `db:"email"`
	}
	var users []User
	err := scanRowsFast(rows, &users)
	if err != nil {
		t.Fatalf("scanRowsFast: %v", err)
	}
	if len(users) != 2 {
		t.Fatalf("expected 2, got %d", len(users))
	}
	if users[0].Name != "Alice" || users[1].Name != "Bob" {
		t.Errorf("unexpected: %+v", users)
	}
}

// --- Benchmarks: reflection vs zero-alloc ---

func BenchmarkScanReflection(b *testing.B) {
	sqlDB, _ := sql.Open("sqlite", ":memory:")
	defer sqlDB.Close()
	_, _ = sqlDB.Exec("CREATE TABLE users (id INTEGER PRIMARY KEY, name TEXT, email TEXT, active INTEGER, age INTEGER)")
	for i := 0; i < 50; i++ {
		_, _ = sqlDB.Exec("INSERT INTO users VALUES (?, ?, ?, ?, ?)", i+1, "user", "e@t.com", 1, 25)
	}
	qb := New(sqlDB, WithDialect(DialectSQLite))

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var users []benchUser
		_, _ = qb.Table("users").Get(&users)
	}
}

func BenchmarkScanCustomFunc(b *testing.B) {
	sqlDB, _ := sql.Open("sqlite", ":memory:")
	defer sqlDB.Close()
	_, _ = sqlDB.Exec("CREATE TABLE users (id INTEGER PRIMARY KEY, name TEXT, email TEXT, active INTEGER, age INTEGER)")
	for i := 0; i < 50; i++ {
		_, _ = sqlDB.Exec("INSERT INTO users VALUES (?, ?, ?, ?, ?)", i+1, "user", "e@t.com", 1, 25)
	}
	qb := New(sqlDB, WithDialect(DialectSQLite))

	scanFn := func(rows *sql.Rows, dest interface{}) error {
		users := dest.(*[]benchUser)
		for rows.Next() {
			var u benchUser
			if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.Active, &u.Age); err != nil {
				return err
			}
			*users = append(*users, u)
		}
		return rows.Err()
	}

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var users []benchUser
		_, _ = qb.Table("users").Select("id", "name", "email", "active", "age").GetWithScanner(ScanFunc(scanFn), &users)
	}
}

func BenchmarkScanFast(b *testing.B) {
	sqlDB, _ := sql.Open("sqlite", ":memory:")
	defer sqlDB.Close()
	_, _ = sqlDB.Exec("CREATE TABLE users (id INTEGER PRIMARY KEY, name TEXT, email TEXT, active INTEGER, age INTEGER)")
	for i := 0; i < 50; i++ {
		_, _ = sqlDB.Exec("INSERT INTO users VALUES (?, ?, ?, ?, ?)", i+1, "user", "e@t.com", 1, 25)
	}
	qb := New(sqlDB, WithDialect(DialectSQLite))

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var users []benchUser
		_, _ = qb.Table("users").GetWithScanner(ScanFunc(scanRowsFast), &users)
	}
}
