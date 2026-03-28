# goqb User Guide: From Beginner to Expert

Welcome to the official User Guide for **goqb** (Go Query Builder). Whether you are a beginner building your first Go backend or an experienced engineer optimizing high-throughput services, this guide will provide you with a structured, step-by-step masterclass on how to use `goqb` effectively.

---

## Table of Contents

1. [Introduction](#1-introduction)
2. [Getting Started](#2-getting-started)
3. [Building Queries (The Basics)](#3-building-queries-the-basics)
4. [Data Manipulation (CRUD)](#4-data-manipulation-crud)
5. [Advanced Querying](#5-advanced-querying)
6. [Reusability & Productivity](#6-reusability--productivity)
7. [Performance & Optimization](#7-performance--optimization)
8. [Production & Enterprise Features](#8-production--enterprise-features)

---

## 1. Introduction

### What is goqb?
**goqb** is a lightweight, high-performance query builder for Go. It provides a chainable, fluent API for constructing SQL queries without the heavy abstraction overhead of traditional ORMs like GORM.

### Core Philosophy
- **Explicit over Implicit:** No "magic" queries happening behind the scenes. What you write is what executes.
- **Performance First:** Designed to minimize memory allocations and utilize prepared statement caching, achieving near raw-SQL speeds.
- **Secure by Default:** Every constructed query uses parameterized binding to prevent SQL injection.

---

## 2. Getting Started

### Installation

Ensure you have Go 1.21 or later, then run:

```bash
go get github.com/wprimadi/goqb
```

### Initializing the Connection

`goqb` acts as a thin wrapper around the standard `database/sql` package. You simply pass your existing SQL connection to initialize it.

```go
package main

import (
    "database/sql"
    "log"

    "github.com/wprimadi/goqb"
    _ "github.com/go-sql-driver/mysql" // Import the driver
)

func main() {
    // 1. Open standard database connection
    db, err := sql.Open("mysql", "user:pass@tcp(127.0.0.1:3306)/mydb")
    if err != nil {
        log.Fatal(err)
    }

    // 2. Wrap it with goqb and specify the dialect
    qb := goqb.New(db, goqb.WithDialect(goqb.DialectMySQL))
    defer qb.Close()

    // Ready to query!
}
```

*Note: Supported dialects currently include `goqb.DialectMySQL`, `goqb.DialectPostgres`, and `goqb.DialectSQLite`.*

---

## 3. Building Queries (The Basics)

### Selecting Data

To select data, specify the table and the target struct. `goqb` automatically maps snake_case database columns to your struct fields using the `db` tag.

```go
type User struct {
    ID    int64  `db:"id"`
    Name  string `db:"name"`
    Email string `db:"email"`
}

var users []User

// SELECT * FROM users
_, err := qb.Table("users").Get(&users)
```

To limit the columns returned:

```go
// SELECT id, name FROM users
_, err := qb.Table("users").Select("id", "name").Get(&users)
```

### Filtering with WHERE

`goqb` makes filtering simple and safe through parameterized inputs.

```go
// Single condition
// SELECT * FROM users WHERE status = 'active'
_, err := qb.Table("users").Where("status = ?", "active").Get(&users)

// Chained AND conditions
// SELECT * FROM users WHERE status = 'active' AND age > 18
_, err = qb.Table("users").
    Where("status = ?", "active").
    Where("age > ?", 18).
    Get(&users)

// OR conditions
_, err = qb.Table("users").
    Where("role = ?", "admin").
    OrWhere("role = ?", "moderator").
    Get(&users)
```

### IN Clauses
No need to manually build placeholders for slices!

```go
// SELECT * FROM users WHERE id IN (1, 2, 3)
_, err := qb.Table("users").WhereIn("id", 1, 2, 3).Get(&users)
```

### Sorting and Limits

```go
// SELECT * FROM users ORDER BY created_at DESC LIMIT 10 OFFSET 20
_, err := qb.Table("users").
    OrderBy("created_at", "DESC").
    Limit(10).
    Offset(20).
    Get(&users)
```

### Fetching a Single Row

Use `.First()` instead of `.Get()` when you only expect one record. It will automatically apply `LIMIT 1` and return `sql.ErrNoRows` if nothing is found.

```go
var user User
_, err := qb.Table("users").Where("id = ?", 1).First(&user)
if err == goqb.ErrNotFound {
    // Handle specific not found scenario
}
```

---

## 4. Data Manipulation (CRUD)

### Inserting Data

Pass a `map[string]interface{}` to insert data.

```go
result, err := qb.Table("users").Insert(map[string]interface{}{
    "name":       "John Doe",
    "email":      "john@example.com",
    "created_at": time.Now(),
})

// Retrieve the newly inserted ID
insertedID := result.LastInsertId()

// Inspect the executed query
fmt.Println(result.SQL())      // INSERT INTO users (created_at, email, name) VALUES (?, ?, ?)
fmt.Println(result.Duration()) // 1.5ms
```

*(For PostgreSQL, use `.InsertReturning()` to get the inserted data back if needed, as PG does not support LastInsertId via the standard driver in all cases).*

### Updating Data

Always chain `.Where()` before `.Update()` to prevent updating the entire table!

```go
result, err := qb.Table("users").
    Where("id = ?", 1).
    Update(map[string]interface{}{
        "name": "John Updated",
    })
fmt.Println(result.RowsAffected()) // 1
```

### Deleting Data

```go
result, err := qb.Table("users").Where("id = ?", 1).Delete()
fmt.Println(result.RowsAffected()) // 1
```

### Upsert (Insert or Update)

Upserts gracefully handle constraints. If a row exists (based on a unique key), it updates it; otherwise, it inserts it.

```go
// MySQL: ON DUPLICATE KEY UPDATE
// Postgres: ON CONFLICT (email) DO UPDATE
_, err := qb.Table("users").Upsert(map[string]interface{}{
    "email": "unique@example.com",
    "name":  "Jane Doe",
}, "email") // "email" parameter is the conflict target (required for Postgres)
```

### Query Introspection

Every execution method returns a `*QueryResult` struct for thread-safe, per-call introspection without any global mutable state.

```go
result, err := qb.Table("users").Where("active = ?", 1).Get(&users)

fmt.Println(result.SQL())          // SELECT * FROM users WHERE active = ?
fmt.Println(result.Args())         // [1]
fmt.Println(result.Duration())     // 2.3ms
fmt.Println(result.RowsAffected()) // 0 (for SELECT)
fmt.Println(result.LastInsertId()) // 0 (for SELECT)
```

For pre-execution inspection, use `ToSQL()`:

```go
query, args := qb.Table("users").Where("id = ?", 1).ToSQL()
// query = "SELECT * FROM users WHERE id = ?"
// args  = [1]
```

#### Debug Mode

Enable verbose SQL logging for a single call chain without affecting the global instance:

```go
// Logs the SQL and args for just this query
result, _ := qb.Debug().Table("users").Where("id = ?", 1).First(&user)
```

---

## 5. Advanced Querying

### Joins

You can combine data from multiple tables fluently.

```go
type OrderDetails struct {
    OrderID   int    `db:"order_id"`
    UserName  string `db:"user_name"`
    Total     int    `db:"total"`
}

var results []OrderDetails

qb.Table("orders").
    Select("orders.id as order_id", "users.name as user_name", "orders.total").
    Join("users", "users.id = orders.user_id").
    Where("orders.status = ?", "completed").
    Get(&results) // returns (*QueryResult, error)
```
Supported join types: `Join()`, `LeftJoin()`, `RightJoin()`, `CrossJoin()`.

### Aggregations

Retrieve mathematical summaries easily:

```go
// Count
totalUsers, _ := qb.Table("users").Where("active = ?", 1).Count()

// Sum
totalRevenue, _ := qb.Table("orders").Sum("amount")

// Max
highestPrice, _ := qb.Table("products").Max("price")
```

---

## 6. Reusability & Productivity

### Pagination Helper

Pagination is often tedious. `goqb` provides a built-in helper that automatically counts total rows and applies offsets.

```go
var users []User
page := 1
perPage := 20

result, err := qb.Table("users").OrderBy("created_at", "DESC").Paginate(page, perPage, &users)

// Use the result object for your frontend response
fmt.Println(result.TotalRows)  // e.g., 1450
fmt.Println(result.TotalPages) // e.g., 73
fmt.Println(result.Data)       // The actual slice
```

### Conditional Queries (When)

Avoid messy `if` statements breaking your query chain by using `.When()`.

```go
// Only filter by role if role is not empty string
qb.Table("users").
    When(role != "", func(b *goqb.Builder) *goqb.Builder {
        return b.Where("role = ?", role)
    }).
    Get(&users) // returns (*QueryResult, error)
```

### Query Scopes (Apply)

Extract common query logic into reusable functions.

```go
// Define a reusable scope
OnlyActive := func(b *goqb.Builder) *goqb.Builder {
    return b.Where("status = ?", "active")
}

Recent := func(b *goqb.Builder) *goqb.Builder {
    return b.OrderBy("created_at", "DESC").Limit(5)
}

// Apply them cleanly
_, err := qb.Table("users").Apply(OnlyActive, Recent).Get(&users)
```

---

## 7. Performance & Optimization

### Query Result Caching

`goqb` includes an in-memory TTL cache to instantly serve read-heavy data.

**Setup:**
```go
qb := goqb.New(db, goqb.WithQueryCache(true))
```

**Usage:**
```go
// This query hits the DB once, then serves from memory for 5 minutes
qb.Table("settings").Cache(5 * time.Minute).Get(&settings)

// Force exactly this one call to bypass cache and hit DB
qb.Table("settings").Cache(5 * time.Minute).NoCache().Get(&settings)
```

### Zero-Allocation Scanner

Standard `.Get()` uses Go's `reflect` package to map fields. For extreme performance bottlenecks (e.g., millions of rows read per second), use `GetWithScanner`.

```go
// Define a hardcoded scanner (no reflection used!)
scanner := goqb.ScanFunc(func(rows *sql.Rows, dest interface{}) error {
    slice := dest.(*[]User)
    for rows.Next() {
        var u User
        if err := rows.Scan(&u.ID, &u.Name, &u.Email); err != nil {
            return err
        }
        *slice = append(*slice, u)
    }
    return rows.Err()
})

_, err := qb.Table("users").GetWithScanner(scanner, &users)
```

---

## 8. Production & Enterprise Features

### Transactions

`goqb` manages transaction lifecycle safely. If your function returns an error, it automatically `ROLLBACK`. If it succeeds, it `COMMIT`.

```go
err := qb.Transaction(func(tx *goqb.Tx) error {
    // Deduct from User A
    _, err := tx.Table("accounts").Where("id = ?", 1).Update(map[string]interface{}{"balance": 900})
    if err != nil { return err } // triggers rollback
    
    // Add to User B
    _, err = tx.Table("accounts").Where("id = ?", 2).Update(map[string]interface{}{"balance": 1100})
    if err != nil { return err } // triggers rollback

    return nil // triggers commit
})
```

### Observability & OpenTelemetry

Integrate `goqb` deeply with Datadog, Prometheus, or Jaeger using the zero-dependency trace hook.

```go
qb := goqb.New(db, goqb.WithTraceFunc(func(ctx context.Context, info goqb.TraceInfo) {
    // Example: Integrating with OpenTelemetry (code outside goqb)
    _, span := tracer.Start(ctx, "database." + info.Operation)
    defer span.End()
    
    span.SetAttributes(
        attribute.String("db.table", info.Table),
        attribute.String("db.query", info.Query),
        attribute.Int64("db.duration_ms", info.Duration.Milliseconds()),
    )
    
    if info.Error != nil {
        span.RecordError(info.Error)
    }
}))
```

### Model Hooks

Perform automated side-effects automatically whenever a table is manipulated. Ideal for audit logs or `updated_at` timestamps.

```go
// Automatically set 'updated_at' before any UPDATE to 'users' table
qb.BeforeUpdate(func(table string, data map[string]interface{}) error {
    if table == "users" {
        data["updated_at"] = time.Now()
    }
    return nil
})
```

### Mocking for Unit Tests

You can test your application logic without spinning up a real database database using `MockDB`.

```go
func TestLogic(t *testing.T) {
    mock := goqb.NewMockDB()
    qb := goqb.NewWithQuerier(mock, goqb.WithDialect(goqb.DialectMySQL))
    
    qb.Table("users").Insert(map[string]interface{}{"name": "Test"})
    
    if mock.QueryCount() != 1 {
        t.Errorf("Expected 1 query to be generated")
    }
    if mock.LastQuery().Query != "INSERT INTO users (name) VALUES (?)" {
        t.Errorf("Wrong query generated")
    }
}
```

---

**You're ready to build!** 
`goqb` is designed to get out of your way and let you write straightforward, predictable Go database logic. Happy coding!
