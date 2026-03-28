// Package goqb provides a lightweight query builder and thin ORM for Go,
// inspired by CodeIgniter 3 style fluency.
//
// Usage:
//
//	qb := goqb.New(db, goqb.WithDebug(true))
//	var users []User
//	err := qb.Table("users").Where("active = ?", true).Get(&users)
package goqb

import (
	"context"
	"database/sql"
	"time"
)

// DB is the main entry point wrapping a *sql.DB with goqb options.
type DB struct {
	db                 *sql.DB
	logLevel           LogLevel
	logger             Logger
	cache              *stmtCache
	dialect            Dialect
	hooks              hookRegistry
	slowQueryThreshold time.Duration
	disablePrepared    bool
	qCache             *queryCache // query result cache (nil = disabled)
	traceFn            TraceFunc   // observability hook (nil = disabled)
}

// New creates a new goqb DB instance wrapping the given *sql.DB.
func New(db *sql.DB, opts ...Option) *DB {
	qb := &DB{
		db:       db,
		logLevel: LogSilent,
		logger:   defaultLogger{},
		dialect:  DialectMySQL,
		cache:    &stmtCache{},
	}
	for _, opt := range opts {
		opt(qb)
	}
	return qb
}

// Debug returns a copy of this DB with debug logging enabled.
// Use this for ad-hoc query inspection without affecting the original instance.
//
// Example:
//
//	db.Debug().Table("users").Where("id = ?", 1).First(&user)
//	// Logs: goqb: SQL: SELECT * FROM users WHERE id = ? LIMIT 1 | Args: [1]
func (d *DB) Debug() *DB {
	return &DB{
		db:                 d.db,
		logLevel:           LogDebug,
		logger:             d.logger,
		cache:              d.cache, // shared pointer, not value copy
		dialect:            d.dialect,
		hooks:              d.hooks,
		slowQueryThreshold: d.slowQueryThreshold,
		disablePrepared:    d.disablePrepared,
		qCache:             d.qCache,
		traceFn:            d.traceFn,
	}
}

// Table starts a new query builder for the given table name.
func (d *DB) Table(name string) *Builder {
	return newBuilder(d, context.Background()).Table(name)
}

// WithContext returns a new query builder with the given context.
// This is the standard entry point for context-aware queries.
func (d *DB) WithContext(ctx context.Context) *ContextDB {
	return &ContextDB{db: d, ctx: ctx}
}

// ContextDB wraps DB with a context for all operations.
type ContextDB struct {
	db  *DB
	ctx context.Context
}

// Table starts a query builder with the stored context.
func (c *ContextDB) Table(name string) *Builder {
	return newBuilder(c.db, c.ctx).Table(name)
}

// Raw starts a raw query with the stored context.
func (c *ContextDB) Raw(query string, args ...interface{}) *RawBuilder {
	return c.db.RawCtx(c.ctx, query, args...)
}

// TableCtx starts a new query builder for the given table name with context.
func (d *DB) TableCtx(ctx context.Context, name string) *Builder {
	return newBuilder(d, ctx).Table(name)
}

// Raw starts a raw SQL query.
func (d *DB) Raw(query string, args ...interface{}) *RawBuilder {
	return &RawBuilder{
		db:    d,
		ctx:   context.Background(),
		query: query,
		args:  args,
	}
}

// RawCtx starts a raw SQL query with context.
func (d *DB) RawCtx(ctx context.Context, query string, args ...interface{}) *RawBuilder {
	return &RawBuilder{
		db:    d,
		ctx:   ctx,
		query: query,
		args:  args,
	}
}

// UnsafeRaw starts a raw SQL query with an explicit warning.
// Use this when you intentionally need unparameterized queries.
// A warning will be logged to alert about potential SQL injection risk.
func (d *DB) UnsafeRaw(query string, args ...interface{}) *RawBuilder {
	if d.logLevel >= LogWarn {
		d.logger.Warn("goqb: UnsafeRaw called, ensure query is safe from injection: %s", query)
	}
	return &RawBuilder{
		db:    d,
		ctx:   context.Background(),
		query: query,
		args:  args,
	}
}

// --- Connection Pool Management ---

// SetMaxOpenConns sets the maximum number of open connections to the database.
func (d *DB) SetMaxOpenConns(n int) {
	d.db.SetMaxOpenConns(n)
}

// SetMaxIdleConns sets the maximum number of idle connections in the pool.
func (d *DB) SetMaxIdleConns(n int) {
	d.db.SetMaxIdleConns(n)
}

// SetConnMaxLifetime sets the maximum lifetime of a connection.
func (d *DB) SetConnMaxLifetime(dur time.Duration) {
	d.db.SetConnMaxLifetime(dur)
}

// Ping verifies the database connection is alive.
func (d *DB) Ping() error {
	return d.db.Ping()
}

// PingContext verifies the database connection with context.
func (d *DB) PingContext(ctx context.Context) error {
	return d.db.PingContext(ctx)
}

// DB returns the underlying *sql.DB for advanced use cases.
func (d *DB) DB() *sql.DB {
	return d.db
}

// Close closes all cached prepared statements and the underlying database connection.
func (d *DB) Close() error {
	d.cache.close()
	return d.db.Close()
}

// FlushCache clears all cached query results.
// This is a no-op if query caching is not enabled.
func (d *DB) FlushCache() {
	if d.qCache != nil {
		d.qCache.flush()
	}
}

// --- Logging helpers ---

// logQuery logs the SQL query at debug level with optional duration.
// Also checks for slow queries if a threshold is configured.
func (d *DB) logQuery(query string, args []interface{}, duration ...time.Duration) {
	if d.logLevel >= LogDebug {
		if len(duration) > 0 {
			d.logger.Debug("goqb: SQL: %s | Args: %v | Duration: %s", query, args, duration[0])
		} else {
			d.logger.Debug("goqb: SQL: %s | Args: %v", query, args)
		}
	}
	// Slow query detection
	if d.slowQueryThreshold > 0 && len(duration) > 0 && duration[0] > d.slowQueryThreshold {
		if d.logLevel >= LogWarn {
			d.logger.Warn("goqb: SLOW QUERY (%s): %s | Args: %v", duration[0], query, args)
		}
	}
}

// logError logs an error at error level.
func (d *DB) logError(op, table string, err error) {
	if d.logLevel >= LogError {
		d.logger.Error("goqb: [%s] %s: %v", op, table, err)
	}
}

// emitTrace calls the configured TraceFunc with query metadata.
// This is a no-op if no TraceFunc is set.
func (d *DB) emitTrace(ctx context.Context, info TraceInfo) {
	if d.traceFn != nil {
		d.traceFn(ctx, info)
	}
}

// prepareQuery converts placeholders to dialect format and returns a prepared statement.
// When prepared statements are disabled, we still prepare but the caller must close it.
// The returned closeFunc should be called after use (it's a no-op for cached stmts).
func (d *DB) prepareQuery(ctx context.Context, query string) (string, *sql.Stmt, func(), error) {
	converted := ReplacePlaceholders(query, d.dialect)
	if d.disablePrepared {
		stmt, err := d.db.PrepareContext(ctx, converted)
		if err != nil {
			return converted, nil, func() {}, err
		}
		return converted, stmt, func() { stmt.Close() }, nil
	}
	stmt, err := d.cache.getOrPrepare(ctx, d.db, converted)
	return converted, stmt, func() {}, err
}

