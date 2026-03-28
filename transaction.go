package goqb

import (
	"context"
	"database/sql"
	"fmt"
	"time"
)

// Tx wraps a database transaction with goqb's fluent API.
type Tx struct {
	tx  *sql.Tx
	db  *DB
	ctx context.Context
}

// Begin starts a new transaction.
func (d *DB) Begin() (*Tx, error) {
	return d.BeginCtx(context.Background())
}

// BeginCtx starts a new transaction with context.
func (d *DB) BeginCtx(ctx context.Context) (*Tx, error) {
	tx, err := d.db.BeginTx(ctx, nil)
	if err != nil {
		return nil, fmt.Errorf("goqb: begin transaction: %w", err)
	}
	return &Tx{tx: tx, db: d, ctx: ctx}, nil
}

// Transaction executes fn within a transaction.
// If fn returns nil, the transaction is committed.
// If fn returns an error or panics, the transaction is rolled back.
func (d *DB) Transaction(fn func(*Tx) error) error {
	return d.TransactionCtx(context.Background(), fn)
}

// TransactionCtx executes fn within a transaction with context.
func (d *DB) TransactionCtx(ctx context.Context, fn func(*Tx) error) error {
	tx, err := d.BeginCtx(ctx)
	if err != nil {
		return err
	}

	defer func() {
		if p := recover(); p != nil {
			_ = tx.Rollback()
			panic(p) // re-panic after rollback
		}
	}()

	if err := fn(tx); err != nil {
		_ = tx.Rollback()
		return err
	}

	return tx.Commit()
}

// Table starts a new query builder within this transaction.
func (t *Tx) Table(name string) *TxBuilder {
	b := newBuilder(t.db, t.ctx).Table(name)
	return &TxBuilder{Builder: b, tx: t}
}

// Raw starts a raw SQL query within this transaction.
func (t *Tx) Raw(query string, args ...interface{}) *TxRawBuilder {
	return &TxRawBuilder{
		tx:    t,
		ctx:   t.ctx,
		query: query,
		args:  args,
	}
}

// Commit commits the transaction.
func (t *Tx) Commit() error {
	if err := t.tx.Commit(); err != nil {
		return fmt.Errorf("goqb: commit: %w", err)
	}
	return nil
}

// Rollback aborts the transaction.
func (t *Tx) Rollback() error {
	if err := t.tx.Rollback(); err != nil {
		return fmt.Errorf("goqb: rollback: %w", err)
	}
	return nil
}

// --- TxBuilder wraps Builder to execute within a transaction ---

// TxBuilder is a Builder that executes within a transaction.
type TxBuilder struct {
	*Builder
	tx *Tx
}

// Get executes a SELECT query within the transaction.
func (tb *TxBuilder) Get(dest interface{}) (*QueryResult, error) {
	query, args := tb.buildSelect()
	converted := ReplacePlaceholders(query, tb.db.dialect)

	start := time.Now()
	tb.db.logQuery(converted, args)

	rows, err := tb.tx.tx.QueryContext(tb.ctx, converted, args...)
	if err != nil {
		return nil, newQueryError("SELECT", tb.table, converted, fmt.Errorf("query: %w", err))
	}
	defer rows.Close()

	scanErr := scanRows(rows, dest)
	dur := time.Since(start)
	if scanErr != nil {
		return nil, scanErr
	}
	return newQueryResult(converted, args, dur), nil
}

// First executes a SELECT with LIMIT 1 within the transaction.
func (tb *TxBuilder) First(dest interface{}) (*QueryResult, error) {
	tb.Limit(1)
	query, args := tb.buildSelect()
	converted := ReplacePlaceholders(query, tb.db.dialect)

	start := time.Now()
	tb.db.logQuery(converted, args)

	rows, err := tb.tx.tx.QueryContext(tb.ctx, converted, args...)
	if err != nil {
		return nil, newQueryError("SELECT", tb.table, converted, fmt.Errorf("query: %w", err))
	}
	defer rows.Close()

	scanErr := scanRow(rows, dest)
	dur := time.Since(start)
	qr := newQueryResult(converted, args, dur)
	if scanErr != nil && scanErr != sql.ErrNoRows {
		return nil, scanErr
	}
	return qr, scanErr
}

// Insert inserts a row within the transaction.
func (tb *TxBuilder) Insert(data map[string]interface{}) (*QueryResult, error) {
	// Run BeforeInsert hooks
	if err := tb.db.runBeforeInsert(tb.table, data); err != nil {
		return nil, fmt.Errorf("goqb: before insert hook: %w", err)
	}

	query, args, err := tb.buildInsert(data)
	if err != nil {
		return nil, err
	}
	converted := ReplacePlaceholders(query, tb.db.dialect)

	start := time.Now()
	tb.db.logQuery(converted, args)

	result, execErr := tb.tx.tx.ExecContext(tb.ctx, converted, args...)
	dur := time.Since(start)
	if execErr != nil {
		return nil, newQueryError("INSERT", tb.table, converted, execErr)
	}

	// Run AfterInsert hooks
	tb.db.runAfterInsert(tb.table, data)

	affected, _ := result.RowsAffected()
	lastID, _ := result.LastInsertId()
	return newExecQueryResult(converted, args, dur, affected, lastID), nil
}

// BulkInsert inserts multiple rows within the transaction.
func (tb *TxBuilder) BulkInsert(data []map[string]interface{}) (*QueryResult, error) {
	query, args, err := tb.buildBulkInsert(data)
	if err != nil {
		return nil, err
	}
	converted := ReplacePlaceholders(query, tb.db.dialect)

	start := time.Now()
	tb.db.logQuery(converted, args)

	result, execErr := tb.tx.tx.ExecContext(tb.ctx, converted, args...)
	dur := time.Since(start)
	if execErr != nil {
		return nil, newQueryError("INSERT", tb.table, converted, execErr)
	}

	affected, _ := result.RowsAffected()
	lastID, _ := result.LastInsertId()
	return newExecQueryResult(converted, args, dur, affected, lastID), nil
}

// Update updates rows within the transaction.
func (tb *TxBuilder) Update(data map[string]interface{}) (*QueryResult, error) {
	// Run BeforeUpdate hooks
	if err := tb.db.runBeforeUpdate(tb.table, data); err != nil {
		return nil, fmt.Errorf("goqb: before update hook: %w", err)
	}

	query, args, err := tb.buildUpdate(data)
	if err != nil {
		return nil, err
	}
	converted := ReplacePlaceholders(query, tb.db.dialect)

	start := time.Now()
	tb.db.logQuery(converted, args)

	result, execErr := tb.tx.tx.ExecContext(tb.ctx, converted, args...)
	dur := time.Since(start)
	if execErr != nil {
		return nil, newQueryError("UPDATE", tb.table, converted, execErr)
	}

	// Run AfterUpdate hooks
	tb.db.runAfterUpdate(tb.table, data)

	affected, _ := result.RowsAffected()
	return newExecQueryResult(converted, args, dur, affected, 0), nil
}

// Delete deletes rows within the transaction.
func (tb *TxBuilder) Delete() (*QueryResult, error) {
	query, args := tb.buildDelete()
	converted := ReplacePlaceholders(query, tb.db.dialect)

	start := time.Now()
	tb.db.logQuery(converted, args)

	result, execErr := tb.tx.tx.ExecContext(tb.ctx, converted, args...)
	dur := time.Since(start)
	if execErr != nil {
		return nil, newQueryError("DELETE", tb.table, converted, execErr)
	}

	affected, _ := result.RowsAffected()
	return newExecQueryResult(converted, args, dur, affected, 0), nil
}

// Exec executes the query within the transaction.
func (tb *TxBuilder) Exec() (*QueryResult, error) {
	query, args := tb.buildSelect()
	converted := ReplacePlaceholders(query, tb.db.dialect)

	start := time.Now()
	tb.db.logQuery(converted, args)

	result, execErr := tb.tx.tx.ExecContext(tb.ctx, converted, args...)
	dur := time.Since(start)
	if execErr != nil {
		return nil, newQueryError("EXEC", tb.table, converted, execErr)
	}

	affected, _ := result.RowsAffected()
	lastID, _ := result.LastInsertId()
	return newExecQueryResult(converted, args, dur, affected, lastID), nil
}

// --- TxRawBuilder executes raw queries within a transaction ---

// TxRawBuilder holds a raw SQL query for execution within a transaction.
type TxRawBuilder struct {
	tx    *Tx
	ctx   context.Context
	query string
	args  []interface{}
}

// Scan executes the raw query within the transaction.
func (r *TxRawBuilder) Scan(dest interface{}) (*QueryResult, error) {
	start := time.Now()
	r.tx.db.logQuery(r.query, r.args)

	rows, err := r.tx.tx.QueryContext(r.ctx, r.query, r.args...)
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

// First executes the raw query and scans the first result within the transaction.
func (r *TxRawBuilder) First(dest interface{}) (*QueryResult, error) {
	start := time.Now()
	r.tx.db.logQuery(r.query, r.args)

	rows, err := r.tx.tx.QueryContext(r.ctx, r.query, r.args...)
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

// Exec executes the raw query within the transaction.
func (r *TxRawBuilder) Exec() (*QueryResult, error) {
	start := time.Now()
	r.tx.db.logQuery(r.query, r.args)

	result, err := r.tx.tx.ExecContext(r.ctx, r.query, r.args...)
	if err != nil {
		return nil, fmt.Errorf("goqb: raw exec error: %w", err)
	}

	dur := time.Since(start)
	affected, _ := result.RowsAffected()
	lastID, _ := result.LastInsertId()
	return newExecQueryResult(r.query, r.args, dur, affected, lastID), nil
}

// ToSQL returns the raw SQL and arguments without executing.
func (r *TxRawBuilder) ToSQL() (string, []interface{}) {
	return r.query, r.args
}
