# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [1.0.0] - 2026-03-28

### Added
- Fluent, chainable query builder API for SELECT, INSERT, UPDATE, DELETE, and UPSERT
- Multi-dialect support: MySQL, PostgreSQL, SQLite
- Thread-safe `QueryResult` introspection on every executed query (`SQL()`, `Args()`, `Duration()`, `RowsAffected()`, `LastInsertId()`)
- `ToSQL()` method for pre-execution SQL inspection
- `Debug()` method for per-chain SQL logging without global side effects
- Parameterized binding and identifier validation for security
- Prepared statement cache for performance
- Zero-allocation scanner (`ScanFunc`, `ScanRowFunc`) for high-throughput workloads
- Transaction management with automatic commit and rollback
- Built-in pagination helper with total row counting
- Aggregation functions: `Count()`, `Sum()`, `Avg()`, `Min()`, `Max()`
- Subquery support via `WhereSubQuery()` and `FromSubQuery()`
- JOIN support: `Join()`, `LeftJoin()`, `RightJoin()`, `CrossJoin()`
- Conditional queries with `When()` and reusable scopes with `Apply()`
- In-memory query result caching with configurable TTL (`Cache()`, `NoCache()`, `FlushCache()`)
- Hook system: `BeforeInsert()`, `AfterInsert()`, `BeforeUpdate()`, `AfterUpdate()`
- Schema introspection: `HasTable()`, `HasColumn()`, `GetColumns()`
- Migration system with `Migrate()` and `Rollback()`
- OpenTelemetry-compatible trace hook via `WithTraceFunc()`
- Query analyzer with actionable warnings via `Analyze()`
- `MockDB` for unit testing without a real database
- `NewTestDB()` helper for in-memory SQLite test databases
- Context support via `WithContext()`, `TableCtx()`, `RawCtx()`
- Connection pool configuration: `SetMaxOpenConns()`, `SetMaxIdleConns()`, `SetConnMaxLifetime()`
- `UnsafeRaw()` for unparameterized queries with explicit warning
- Code generator (`goqb-gen`) for zero-reflection scanner functions
