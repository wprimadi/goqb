package goqb

import (
	"database/sql"
	"fmt"
	"testing"

	_ "modernc.org/sqlite"
)

// setupBenchDB creates an in-memory SQLite with seeded data for benchmarks.
func setupBenchDB(b *testing.B) (*DB, *sql.DB) {
	b.Helper()
	sqlDB, err := sql.Open("sqlite", ":memory:")
	if err != nil {
		b.Fatalf("open: %v", err)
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
		b.Fatalf("create table: %v", err)
	}

	// Seed 100 rows
	for i := 0; i < 100; i++ {
		_, err = sqlDB.Exec(
			"INSERT INTO users (name, email, active, age) VALUES (?, ?, ?, ?)",
			fmt.Sprintf("user_%d", i),
			fmt.Sprintf("user_%d@example.com", i),
			i%2,
			20+i%40,
		)
		if err != nil {
			b.Fatalf("seed: %v", err)
		}
	}

	qb := New(sqlDB)
	return qb, sqlDB
}

type benchUser struct {
	ID     int64  `db:"id"`
	Name   string `db:"name"`
	Email  string `db:"email"`
	Active int    `db:"active"`
	Age    int    `db:"age"`
}

// --- SQL Build Benchmarks ---

func BenchmarkBuilderSelect(b *testing.B) {
	db := &DB{cache: &stmtCache{}}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		newBuilder(db, nil).Table("users").Select("id", "name", "email").
			Where("active = ?", 1).
			Limit(10).
			buildSelect()
	}
}

func BenchmarkBuilderComplexSelect(b *testing.B) {
	db := &DB{cache: &stmtCache{}}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		newBuilder(db, nil).Table("users").
			Select("id", "name", "email", "age").
			Where("active = ?", 1).
			Where("age > ?", 18).
			OrWhere("role = ?", "admin").
			WhereIn("id", 1, 2, 3, 4, 5).
			OrderBy("name", "ASC").
			OrderBy("age", "DESC").
			GroupBy("department").
			Limit(25).
			Offset(50).
			buildSelect()
	}
}

func BenchmarkBuilderInsert(b *testing.B) {
	db := &DB{cache: &stmtCache{}}
	data := map[string]interface{}{
		"name":   "test",
		"email":  "test@example.com",
		"active": 1,
		"age":    25,
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		newBuilder(db, nil).Table("users").buildInsert(data)
	}
}

// --- Execution Benchmarks: goqb vs raw SQL ---

func BenchmarkGetGoqb(b *testing.B) {
	qb, sqlDB := setupBenchDB(b)
	defer sqlDB.Close()

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var users []benchUser
		if _, err := qb.Table("users").Where("active = ?", 1).Limit(10).Get(&users); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkGetRawSQL(b *testing.B) {
	_, sqlDB := setupBenchDB(b)
	defer sqlDB.Close()

	stmt, _ := sqlDB.Prepare("SELECT * FROM users WHERE active = ? LIMIT 10")
	defer stmt.Close()

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		rows, err := stmt.Query(1)
		if err != nil {
			b.Fatal(err)
		}
		var users []benchUser
		for rows.Next() {
			var u benchUser
			if err := rows.Scan(&u.ID, &u.Name, &u.Email, &u.Active, &u.Age); err != nil {
				b.Fatal(err)
			}
			users = append(users, u)
		}
		rows.Close()
	}
}

func BenchmarkFirstGoqb(b *testing.B) {
	qb, sqlDB := setupBenchDB(b)
	defer sqlDB.Close()

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var user benchUser
		if _, err := qb.Table("users").Where("id = ?", 50).First(&user); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkFirstRawSQL(b *testing.B) {
	_, sqlDB := setupBenchDB(b)
	defer sqlDB.Close()

	stmt, _ := sqlDB.Prepare("SELECT * FROM users WHERE id = ? LIMIT 1")
	defer stmt.Close()

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		var u benchUser
		if err := stmt.QueryRow(50).Scan(&u.ID, &u.Name, &u.Email, &u.Active, &u.Age); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkInsertGoqb(b *testing.B) {
	qb, sqlDB := setupBenchDB(b)
	defer sqlDB.Close()

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := qb.Table("users").Insert(map[string]interface{}{
			"name":   "bench",
			"email":  "bench@test.com",
			"active": 1,
			"age":    30,
		})
		if err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkInsertRawSQL(b *testing.B) {
	_, sqlDB := setupBenchDB(b)
	defer sqlDB.Close()

	stmt, _ := sqlDB.Prepare("INSERT INTO users (active, age, email, name) VALUES (?, ?, ?, ?)")
	defer stmt.Close()

	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		_, err := stmt.Exec(1, 30, "bench@test.com", "bench")
		if err != nil {
			b.Fatal(err)
		}
	}
}
