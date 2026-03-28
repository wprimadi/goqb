# goqb

![goqb banner](BANNER.jpeg)

[![Go Reference](https://pkg.go.dev/badge/github.com/wprimadi/goqb.svg)](https://pkg.go.dev/github.com/wprimadi/goqb)
[![Go Report Card](https://goreportcard.com/badge/github.com/wprimadi/goqb)](https://goreportcard.com/report/github.com/wprimadi/goqb)
[![License: MIT](https://img.shields.io/badge/License-MIT-blue.svg)](LICENSE)

A lightweight, high-performance SQL query builder for Go. Build SQL queries with a fluent API while maintaining near raw-SQL performance.

**goqb is not an ORM.** It's a thin, composable layer over `database/sql` that gives you the safety of parameterized queries with the clarity of knowing exactly what SQL runs.

## Why goqb?

Most Go database libraries fall into two extremes:

- ORMs that hide SQL but introduce unpredictability and overhead
- Low-level tools that require manual query construction

**goqb sits in the middle:**

- Write expressive queries without losing control
- Keep performance close to raw SQL
- Avoid hidden behavior and magic

If you like `database/sql` but want better ergonomics, goqb is for you.

## Design Principles

- **Explicit over implicit**: no hidden queries or magic behavior
- **Performance first**: minimal allocations, efficient execution paths
- **Composable**: small building blocks, no monolithic abstractions
- **Safe by default**: parameter binding and validation everywhere

## Features

- **Fluent API**: chainable query builder inspired by CI3-style fluency
- **Multi-dialect**: MySQL, PostgreSQL, SQLite out of the box
- **Secure by default**: parameterized binding, identifier validation, no string concatenation
- **High performance**: prepared statement cache, zero-allocation scanner, minimal reflection
- **Production ready**: connection pool management, hooks, migrations, slow query detection
- **Zero magic**: what you write is what executes

## Installation

```bash
go get github.com/wprimadi/goqb
```

**Requirements:** Go 1.21+

## Quick Start

```go
package main

import (
    "database/sql"
    "fmt"

    "github.com/wprimadi/goqb"
    _ "github.com/go-sql-driver/mysql"
)

type User struct {
    ID    int64  `db:"id"`
    Name  string `db:"name"`
    Email string `db:"email"`
}

func main() {
    db, _ := sql.Open("mysql", "user:pass@tcp(127.0.0.1:3306)/mydb")
    qb := goqb.New(db, goqb.WithDialect(goqb.DialectMySQL))
    defer qb.Close()

    // SELECT
    var users []User
    _, err := qb.Table("users").Where("active = ?", 1).OrderBy("name", "ASC").Get(&users)

    // INSERT returns a *QueryResult with SQL(), Args(), RowsAffected(), LastInsertId()
    result, err := qb.Table("users").Insert(map[string]interface{}{
        "name":  "Alice",
        "email": "alice@example.com",
    })
    fmt.Println(result.LastInsertId()) // 1
    fmt.Println(result.SQL())          // INSERT INTO users (email, name) VALUES (?, ?)

    // UPDATE
    _, err = qb.Table("users").Where("id = ?", 1).Update(map[string]interface{}{
        "name": "Alice Updated",
    })

    // DELETE
    _, err = qb.Table("users").Where("id = ?", 1).Delete()
    _ = err
}
```

## Usage Guide

### Context Support

```go
ctx := context.Background()

// Option 1: WithContext entry point
_, err := qb.WithContext(ctx).Table("users").Get(&users)

// Option 2: TableCtx
_, err = qb.TableCtx(ctx, "users").Get(&users)
```

### Joins

```go
_, err := qb.Table("orders").
    Select("orders.id", "users.name", "orders.total").
    Join("users", "users.id = orders.user_id").
    LeftJoin("coupons", "coupons.id = orders.coupon_id").
    Where("orders.total > ?", 100).
    Get(&results)
```

### Aggregation

```go
count, _ := qb.Table("users").Where("active = ?", 1).Count()
total, _ := qb.Table("orders").Sum("amount")
avg, _   := qb.Table("products").Avg("price")
min, _   := qb.Table("products").Min("price")
max, _   := qb.Table("products").Max("price")
```

### Transactions

```go
err := qb.Transaction(func(tx *goqb.Tx) error {
    _, err := tx.Table("accounts").Where("id = ?", 1).Update(map[string]interface{}{
        "balance": 900,
    })
    if err != nil { return err }
    _, err = tx.Table("accounts").Where("id = ?", 2).Update(map[string]interface{}{
        "balance": 1100,
    })
    return err // commit on nil; rollback on error
})
```

### Upsert

```go
// MySQL: ON DUPLICATE KEY UPDATE
// PostgreSQL: ON CONFLICT ... DO UPDATE
_, err := qb.Table("users").Upsert(map[string]interface{}{
    "email": "alice@example.com",
    "name":  "Alice",
}, "email") // conflict column
```

### Pagination

```go
var users []User
result, _ := qb.Table("users").OrderBy("id", "ASC").Paginate(1, 20, &users)
// result.TotalRows  total matching rows
// result.TotalPages total pages
// result.Page       current page
// result.PerPage    items per page
// result.Data       the scanned data slice
```

### Conditional Queries (When)

```go
qb.Table("users").
    When(onlyActive, func(b *goqb.Builder) *goqb.Builder {
        return b.Where("active = ?", 1)
    }).
    When(hasRole, func(b *goqb.Builder) *goqb.Builder {
        return b.Where("role = ?", role)
    }).
    Get(&users) // returns (*QueryResult, error)
```

### Scopes (Reusable Query Fragments)

```go
active := func(b *goqb.Builder) *goqb.Builder {
    return b.Where("active = ?", 1)
}
recent := func(b *goqb.Builder) *goqb.Builder {
    return b.OrderBy("created_at", "DESC").Limit(10)
}

qb.Table("users").Apply(active, recent).Get(&users) // returns (*QueryResult, error)
```

### Raw Queries

```go
var users []User
qb.Raw("SELECT * FROM users WHERE score > ?", 90).Scan(&users) // returns (*QueryResult, error)
```

### Query Introspection

Every execution method returns a `*QueryResult` for thread-safe introspection:

```go
result, err := qb.Table("users").Where("id = ?", 1).First(&user)
fmt.Println(result.SQL())          // SELECT * FROM users WHERE id = ? LIMIT 1
fmt.Println(result.Args())         // [1]
fmt.Println(result.Duration())     // 1.23ms
fmt.Println(result.RowsAffected()) // 0 (SELECT queries)
fmt.Println(result.LastInsertId()) // 0 (SELECT queries)
```

### Debugging

```go
// Get SQL without executing
query, args := qb.Table("users").Where("id = ?", 1).ToSQL()
// query = "SELECT * FROM users WHERE id = ?"
// args  = [1]

// Debug mode: logs SQL for a single chain without affecting the global instance
result, _ := qb.Debug().Table("users").Where("id = ?", 1).First(&user)
// Logs: goqb: SQL: SELECT * FROM users WHERE id = ? LIMIT 1 | Args: [1]

// Inspect query from any result
fmt.Println(result.SQL(), result.Duration())

// EXPLAIN
plan, _ := qb.Table("users").Where("id = ?", 1).Explain()
```

### Hooks

```go
qb.BeforeInsert(func(table string, data map[string]interface{}) error {
    data["created_at"] = time.Now()
    return nil
})

qb.AfterUpdate(func(table string, data map[string]interface{}) error {
    log.Printf("updated %s: %v", table, data)
    return nil
})
```

### Migrations

```go
migrations := []goqb.Migration{
    {
        ID:   "001_create_users",
        Up:   "CREATE TABLE users (id INTEGER PRIMARY KEY, name TEXT, email TEXT)",
        Down: "DROP TABLE users",
    },
    {
        ID:   "002_add_avatar",
        Up:   "ALTER TABLE users ADD COLUMN avatar TEXT",
        Down: "ALTER TABLE users DROP COLUMN avatar",
    },
}

qb.Migrate(migrations)       // apply pending
qb.Rollback(migrations, 1)   // rollback last 1
```

### Schema Introspection

```go
qb.HasTable("users")             // true
qb.HasColumn("users", "email")   // true
cols, _ := qb.GetColumns("users") // []ColumnInfo{Name, Type, Nullable}
```

### Connection Pool

```go
qb.SetMaxOpenConns(25)
qb.SetMaxIdleConns(5)
qb.SetConnMaxLifetime(5 * time.Minute)
```

### Zero-Allocation Scanner

For maximum performance, use `ScanFunc` to avoid reflection:

```go
var users []User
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

## Database Support

### Tier 1: Fully Supported ✅

| Database | Dialect | Placeholder | Upsert | RETURNING |
|----------|---------|------------|--------|-----------|
| MySQL / MariaDB | `DialectMySQL` | `?` | `ON DUPLICATE KEY UPDATE` | ❌ |
| PostgreSQL | `DialectPostgres` | `$1, $2, ...` | `ON CONFLICT ... DO UPDATE` | ✅ |
| SQLite | `DialectSQLite` | `?` | `ON CONFLICT ... DO UPDATE` | ❌ |

### Tier 2: Planned 🔄

| Database | Notes |
|----------|-------|
| SQL Server | PostgreSQL-compatible dialect planned |
| CockroachDB | Uses PostgreSQL wire protocol and is expected to work with `DialectPostgres` |

### Tier 3: Community / Optional 🌐

| Database | Notes |
|----------|-------|
| Oracle | Requires dedicated dialect + external driver (`godror`) |

```go
qb := goqb.New(db, goqb.WithDialect(goqb.DialectPostgres))
```

## Options

```go
qb := goqb.New(db,
    goqb.WithDialect(goqb.DialectMySQL),
    goqb.WithDebug(true),                              // log all queries
    goqb.WithLogLevel(goqb.LogWarn),                   // set log level
    goqb.WithLogger(myLogger),                         // custom logger
    goqb.WithSlowQueryThreshold(100 * time.Millisecond), // slow query warning
    goqb.WithPreparedStatements(false),                // disable stmt cache
    goqb.WithQueryCache(true),                         // enable query result cache
)
```

### Query Result Cache

Cache SELECT results in-memory with TTL. Requires `WithQueryCache(true)`.

```go
qb := goqb.New(db, goqb.WithQueryCache(true))

// Cache this query for 5 minutes
qb.Table("users").Cache(5 * time.Minute).Get(&users)

// Bypass cache for fresh data
qb.Table("users").Cache(5 * time.Minute).NoCache().Get(&users)

// Clear all cached results
qb.FlushCache()
```

## Testing

goqb provides testing utilities:

```go
func TestUserCreate(t *testing.T) {
    qb := goqb.NewTestDB(t)  // in-memory SQLite
    defer qb.Close()

    qb.DB().Exec("CREATE TABLE users (id INTEGER PRIMARY KEY, name TEXT)")

    // Auto-rollback transaction for test isolation
    goqb.TestTransaction(t, qb, func(tx *goqb.Tx) {
        tx.Table("users").Insert(map[string]interface{}{"name": "Test"})
        // data is visible here but rolled back after
    })
}
```

### MockDB (Unit Testing Without DB)

Use `MockDB` to test query generation without a real database:

```go
func TestQueryGeneration(t *testing.T) {
    mock := goqb.NewMockDB()
    // MockDB satisfies the goqb.Querier interface
    // Record queries, assert on query count, inspect last query
    mock.ExecContext(ctx, "INSERT INTO users (name) VALUES (?)", "Alice")

    if mock.QueryCount() != 1 { t.Error("expected 1 query") }
    if mock.LastQuery().Query != "INSERT INTO users (name) VALUES (?)" {
        t.Error("unexpected query")
    }

    mock.Reset() // clear history
}
```

## Observability

### TraceFunc (OpenTelemetry / APM Integration)

goqb provides a zero-dependency trace hook for integrating with any APM system.
No external packages are required. Bring your own tracer:

```go
qb := goqb.New(db, goqb.WithTraceFunc(func(ctx context.Context, info goqb.TraceInfo) {
    _, span := tracer.Start(ctx, "goqb."+info.Operation)
    defer span.End()
    span.SetAttributes(
        attribute.String("db.statement", info.Query),
        attribute.String("db.table", info.Table),
        attribute.Int64("db.duration_ms", info.Duration.Milliseconds()),
    )
    if info.Error != nil {
        span.RecordError(info.Error)
    }
}))
```

`TraceInfo` fields: `Operation`, `Table`, `Query`, `Args`, `Duration`, `Error`, `Cached`.


## Security

goqb enforces security by design:

- ✅ **All queries use parameterized binding** to prevent string concatenation
- ✅ **Identifier validation** ensures table and column names are validated via regex
- ✅ **`UnsafeRaw()` is explicit** and a warning is logged when used
- ✅ **`ValidateIdentifier()`** provides a public API for custom validation

```go
// Safe (parameterized)
qb.Table("users").Where("id = ?", userInput).Get(&user)

// Unsafe: explicit opt-in with warning
qb.UnsafeRaw("SELECT * FROM " + tableName)
```

## Benchmarks

Run benchmarks:

```bash
go test -bench=. -benchmem ./...
```

## goqb vs Alternatives

| Feature | goqb | GORM | sqlx |
|---------|------|------|------|
| Fluent query builder | ✅ | ✅ | ❌ |
| Near raw-SQL perf | ✅ | ❌ | ✅ |
| No hidden queries | ✅ | ❌ | ✅ |
| Multi-dialect | ✅ | ✅ | ❌ |
| Zero-alloc scanner | ✅ | ❌ | ❌ |
| Migration system | ✅ | ✅ | ❌ |
| Hook system | ✅ | ✅ | ❌ |
| Lightweight | ✅ | ❌ | ✅ |

## Contributing

Contributions are welcome! Please:

1. Fork the repository
2. Create a feature branch (`git checkout -b feature/my-feature`)
3. Write tests for new features
4. Ensure `go test -race ./...` passes
5. Submit a pull request

## License

MIT License. See [LICENSE](LICENSE) for details.
