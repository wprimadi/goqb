package goqb

import (
	"context"
	"time"
)

// TraceFunc is called for every query execution with timing and metadata.
// Use this to integrate with OpenTelemetry, Datadog, or any APM tool.
//
// Parameters:
//   - ctx: the query context
//   - info: metadata about the executed query
//
// Example with OpenTelemetry:
//
//	qb := goqb.New(db, goqb.WithTraceFunc(func(ctx context.Context, info goqb.TraceInfo) {
//	    _, span := tracer.Start(ctx, "goqb."+info.Operation)
//	    defer span.End()
//	    span.SetAttributes(
//	        attribute.String("db.statement", info.Query),
//	        attribute.String("db.table", info.Table),
//	        attribute.Int64("db.duration_ms", info.Duration.Milliseconds()),
//	    )
//	    if info.Error != nil {
//	        span.RecordError(info.Error)
//	    }
//	}))
type TraceFunc func(ctx context.Context, info TraceInfo)

// TraceInfo holds metadata about an executed query for observability.
type TraceInfo struct {
	// Operation is the type of query: "SELECT", "INSERT", "UPDATE", "DELETE", etc.
	Operation string
	// Table is the target table name.
	Table string
	// Query is the final SQL query string (with dialect placeholders applied).
	Query string
	// Args are the query arguments.
	Args []interface{}
	// Duration is how long the query took to execute.
	Duration time.Duration
	// Error is non-nil if the query failed.
	Error error
	// Cached is true if the result was served from query cache.
	Cached bool
}
