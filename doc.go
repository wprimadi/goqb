// Package goqb is a lightweight, high-performance SQL query builder for Go.
//
// goqb provides a fluent, chainable API for building and executing SQL queries
// against MySQL, PostgreSQL, and SQLite databases. It is not an ORM. It is a
// thin, composable layer over database/sql that gives you the safety of
// parameterized queries with the clarity of knowing exactly what SQL runs.
//
// # Quick Start
//
//	qb := goqb.New(db, goqb.WithDialect(goqb.DialectMySQL))
//
//	var users []User
//	result, err := qb.Table("users").Where("active = ?", 1).Get(&users)
//
//	fmt.Println(result.SQL())      // SELECT * FROM users WHERE active = ?
//	fmt.Println(result.Duration()) // 1.2ms
//
// # Thread-Safe Introspection
//
// Every execution method returns a *QueryResult struct that exposes the
// SQL, arguments, duration, rows affected, and last insert ID for the
// specific call. There is no global mutable state.
//
// # Security
//
// All queries use parameterized binding. Table and column identifiers are
// validated against a strict regex. UnsafeRaw requires explicit opt-in.
package goqb
