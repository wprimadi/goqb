package goqb

import "time"

// Option configures a DB instance.
type Option func(*DB)

// WithDebug enables debug-level logging (shorthand for WithLogLevel(LogDebug)).
func WithDebug(enabled bool) Option {
	return func(db *DB) {
		if enabled {
			db.logLevel = LogDebug
		} else {
			db.logLevel = LogSilent
		}
	}
}

// WithLogLevel sets the logging verbosity.
func WithLogLevel(level LogLevel) Option {
	return func(db *DB) {
		db.logLevel = level
	}
}

// WithLogger sets a custom logger implementation.
func WithLogger(l Logger) Option {
	return func(db *DB) {
		db.logger = l
	}
}

// WithDialect sets the SQL dialect for database-specific syntax.
// Available dialects: DialectMySQL, DialectPostgres, DialectSQLite.
func WithDialect(d Dialect) Option {
	return func(db *DB) {
		db.dialect = d
	}
}

// WithSlowQueryThreshold sets the duration after which a query is logged as slow.
// Set to 0 to disable slow query detection.
func WithSlowQueryThreshold(d time.Duration) Option {
	return func(db *DB) {
		db.slowQueryThreshold = d
	}
}

// WithPreparedStatements enables or disables the prepared statement cache.
// Enabled by default. Disable for environments that don't support prepared statements.
func WithPreparedStatements(enabled bool) Option {
	return func(db *DB) {
		db.disablePrepared = !enabled
	}
}

// WithQueryCache enables in-memory query result caching.
// When enabled, SELECT queries using Cache(ttl) will cache results
// and return cached data on subsequent identical queries within the TTL.
func WithQueryCache(enabled bool) Option {
	return func(db *DB) {
		if enabled {
			db.qCache = newQueryCache()
		} else {
			db.qCache = nil
		}
	}
}

// WithTraceFunc sets the trace callback for observability and APM integration.
// The TraceFunc is called after every query execution with timing and metadata.
// Use this to integrate with OpenTelemetry, Datadog, Prometheus, or any monitoring tool
// without adding external dependencies to goqb's core.
//
// Example:
//
//	qb := goqb.New(db, goqb.WithTraceFunc(func(ctx context.Context, info goqb.TraceInfo) {
//	    // Record to your APM/tracing system
//	    span.SetAttributes(attribute.String("db.statement", info.Query))
//	}))
func WithTraceFunc(fn TraceFunc) Option {
	return func(db *DB) {
		db.traceFn = fn
	}
}
