package goqb

import (
	"context"
	"fmt"
	"time"
)

// RawBuilder holds a raw SQL query for execution.
type RawBuilder struct {
	db    *DB
	ctx   context.Context
	query string
	args  []interface{}
}

// Scan executes the raw query and scans all results into dest.
// dest must be a pointer to a slice of structs.
func (r *RawBuilder) Scan(dest interface{}) (*QueryResult, error) {
	start := time.Now()
	r.db.logQuery(r.query, r.args)

	rows, err := r.db.db.QueryContext(r.ctx, r.query, r.args...)
	if err != nil {
		return nil, fmt.Errorf("goqb: raw query error: %w", err)
	}
	defer rows.Close()

	scanErr := scanRows(rows, dest)
	dur := time.Since(start)
	if scanErr != nil {
		return nil, scanErr
	}
	return newQueryResult(r.query, r.args, dur), nil
}

// First executes the raw query and scans the first result into dest.
// dest must be a pointer to a struct.
func (r *RawBuilder) First(dest interface{}) (*QueryResult, error) {
	start := time.Now()
	r.db.logQuery(r.query, r.args)

	rows, err := r.db.db.QueryContext(r.ctx, r.query, r.args...)
	if err != nil {
		return nil, fmt.Errorf("goqb: raw query error: %w", err)
	}
	defer rows.Close()

	scanErr := scanRow(rows, dest)
	dur := time.Since(start)
	if scanErr != nil {
		return nil, scanErr
	}
	return newQueryResult(r.query, r.args, dur), nil
}

// Exec executes the raw query and returns the result.
func (r *RawBuilder) Exec() (*QueryResult, error) {
	start := time.Now()
	r.db.logQuery(r.query, r.args)

	result, err := r.db.db.ExecContext(r.ctx, r.query, r.args...)
	if err != nil {
		return nil, fmt.Errorf("goqb: raw exec error: %w", err)
	}

	dur := time.Since(start)
	affected, _ := result.RowsAffected()
	lastID, _ := result.LastInsertId()
	return newExecQueryResult(r.query, r.args, dur, affected, lastID), nil
}

// ToSQL returns the raw SQL and arguments without executing.
func (r *RawBuilder) ToSQL() (string, []interface{}) {
	return r.query, r.args
}
