package goqb

import (
	"database/sql"
	"fmt"
	"reflect"
	"time"
)

// ScanFunc is a user-provided or generated scanner function that scans rows
// into a destination without using reflection. This enables zero-allocation
// scanning when used with generated code.
//
// Example generated scanner:
//
//	func ScanUsers(rows *sql.Rows, dest interface{}) error {
//	    users := dest.(*[]User)
//	    for rows.Next() {
//	        var u User
//	        if err := rows.Scan(&u.ID, &u.Name, &u.Email); err != nil {
//	            return err
//	        }
//	        *users = append(*users, u)
//	    }
//	    return rows.Err()
//	}
type ScanFunc func(rows *sql.Rows, dest interface{}) error

// ScanRowFunc is a scanner for a single row (used with First).
type ScanRowFunc func(rows *sql.Rows, dest interface{}) error

// GetWithScanner executes a SELECT query and uses the provided ScanFunc
// to scan results, bypassing reflection entirely.
func (b *Builder) GetWithScanner(scanFn ScanFunc, dest interface{}) (*QueryResult, error) {
	query, args := b.buildSelect()

	start := time.Now()
	converted, stmt, stmtClose, err := b.db.prepareQuery(b.ctx, query)
	defer stmtClose()
	if err != nil {
		qErr := newQueryError("SELECT", b.table, converted, fmt.Errorf("prepare: %w", err))
		b.db.logError("SELECT", b.table, err)
		return nil, qErr
	}

	rows, err := stmt.QueryContext(b.ctx, args...)
	if err != nil {
		qErr := newQueryError("SELECT", b.table, converted, fmt.Errorf("query: %w", err))
		b.db.logError("SELECT", b.table, err)
		return nil, qErr
	}
	defer rows.Close()

	scanErr := scanFn(rows, dest)
	dur := time.Since(start)
	b.db.logQuery(converted, args, dur)
	if scanErr != nil {
		b.db.logError("SELECT", b.table, scanErr)
		return nil, scanErr
	}
	return newQueryResult(converted, args, dur), nil
}

// FirstWithScanner executes a SELECT with LIMIT 1 and uses the provided
// ScanRowFunc to scan the result without reflection.
func (b *Builder) FirstWithScanner(scanFn ScanRowFunc, dest interface{}) (*QueryResult, error) {
	b.Limit(1)
	query, args := b.buildSelect()

	start := time.Now()
	converted, stmt, stmtClose, err := b.db.prepareQuery(b.ctx, query)
	defer stmtClose()
	if err != nil {
		qErr := newQueryError("SELECT", b.table, converted, fmt.Errorf("prepare: %w", err))
		b.db.logError("SELECT", b.table, err)
		return nil, qErr
	}

	rows, err := stmt.QueryContext(b.ctx, args...)
	if err != nil {
		qErr := newQueryError("SELECT", b.table, converted, fmt.Errorf("query: %w", err))
		b.db.logError("SELECT", b.table, err)
		return nil, qErr
	}
	defer rows.Close()

	if !rows.Next() {
		dur := time.Since(start)
		b.db.logQuery(converted, args, dur)
		if err := rows.Err(); err != nil {
			return nil, fmt.Errorf("goqb: rows error: %w", err)
		}
		return newQueryResult(converted, args, dur), sql.ErrNoRows
	}

	scanErr := scanFn(rows, dest)
	dur := time.Since(start)
	b.db.logQuery(converted, args, dur)
	if scanErr != nil {
		b.db.logError("SELECT", b.table, scanErr)
		return nil, scanErr
	}
	return newQueryResult(converted, args, dur), nil
}

// scanRowsFast is an optimized scanner that pre-allocates scan destinations
// and reuses them across rows, reducing allocations per row.
func scanRowsFast(rows *sql.Rows, dest interface{}) error {
	destVal := reflect.ValueOf(dest)
	if destVal.Kind() != reflect.Ptr || destVal.Elem().Kind() != reflect.Slice {
		return fmt.Errorf("%w: must be pointer to slice, got %T", ErrInvalidDest, dest)
	}

	sliceVal := destVal.Elem()
	elemType := sliceVal.Type().Elem()

	isPtr := elemType.Kind() == reflect.Ptr
	if isPtr {
		elemType = elemType.Elem()
	}

	if elemType.Kind() != reflect.Struct {
		return fmt.Errorf("%w: slice element must be struct, got %s", ErrInvalidDest, elemType.Kind())
	}

	columns, err := rows.Columns()
	if err != nil {
		return fmt.Errorf("goqb: failed to get columns: %w", err)
	}

	fieldMap := buildFieldMap(elemType)

	// Pre-compute column-to-field index mapping (done once)
	colFieldIdx := make([]int, len(columns))
	for i, col := range columns {
		if idx, ok := fieldMap[col]; ok {
			colFieldIdx[i] = idx
		} else {
			colFieldIdx[i] = -1 // no matching field
		}
	}

	// Pre-allocate scan destination slice (reused across rows)
	scanDest := make([]interface{}, len(columns))
	var discard interface{}

	// Pre-allocate estimated capacity for result slice
	newSlice := reflect.MakeSlice(sliceVal.Type(), 0, 16)

	for rows.Next() {
		elem := reflect.New(elemType).Elem()

		// Build scan destinations using pre-computed mapping
		for i, fidx := range colFieldIdx {
			if fidx >= 0 {
				scanDest[i] = elem.Field(fidx).Addr().Interface()
			} else {
				scanDest[i] = &discard
			}
		}

		if err := rows.Scan(scanDest...); err != nil {
			return fmt.Errorf("goqb: scan error: %w", err)
		}

		if isPtr {
			ptr := reflect.New(elemType)
			ptr.Elem().Set(elem)
			newSlice = reflect.Append(newSlice, ptr)
		} else {
			newSlice = reflect.Append(newSlice, elem)
		}
	}

	sliceVal.Set(newSlice)
	return rows.Err()
}
