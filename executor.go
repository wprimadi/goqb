package goqb

import (
	"database/sql"
	"fmt"
	"reflect"
	"strings"
	"time"
)

// Get executes a SELECT query and scans all results into dest.
// dest must be a pointer to a slice of structs.
// Returns a QueryResult for query introspection.
func (b *Builder) Get(dest interface{}) (*QueryResult, error) {
	query, args := b.buildSelect()

	// Check cache
	if b.cacheTTL > 0 && !b.noCache && b.db.qCache != nil {
		key := cacheKey(query+b.table, args)
		if cached, ok := b.db.qCache.get(key); ok {
			// Copy cached value to dest via reflection
			reflect.ValueOf(dest).Elem().Set(reflect.ValueOf(cached))
			if b.db.logLevel >= LogDebug {
				b.db.logger.Debug("goqb: CACHE HIT: %s", query)
			}
			return newQueryResult(query, args, 0), nil
		}
	}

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

	scanErr := scanRows(rows, dest)
	dur := time.Since(start)
	b.db.logQuery(converted, args, dur)
	b.db.emitTrace(b.ctx, TraceInfo{Operation: "SELECT", Table: b.table, Query: converted, Args: args, Duration: dur, Error: scanErr})
	if scanErr != nil {
		b.db.logError("SELECT", b.table, scanErr)
		return nil, scanErr
	}

	// Store in cache
	if b.cacheTTL > 0 && !b.noCache && b.db.qCache != nil {
		key := cacheKey(query+b.table, args)
		// Store a copy of the dereferenced value
		b.db.qCache.set(key, reflect.ValueOf(dest).Elem().Interface(), b.cacheTTL)
	}

	return newQueryResult(converted, args, dur), nil
}

// First executes a SELECT query with LIMIT 1 and scans the result into dest.
// dest must be a pointer to a struct.
// Returns sql.ErrNoRows if no row is found.
func (b *Builder) First(dest interface{}) (*QueryResult, error) {
	b.Limit(1)
	query, args := b.buildSelect()

	// Check cache
	if b.cacheTTL > 0 && !b.noCache && b.db.qCache != nil {
		key := cacheKey("first:"+query+b.table, args)
		if cached, ok := b.db.qCache.get(key); ok {
			reflect.ValueOf(dest).Elem().Set(reflect.ValueOf(cached))
			if b.db.logLevel >= LogDebug {
				b.db.logger.Debug("goqb: CACHE HIT: %s", query)
			}
			return newQueryResult(query, args, 0), nil
		}
	}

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

	scanErr := scanRow(rows, dest)
	dur := time.Since(start)
	b.db.logQuery(converted, args, dur)
	b.db.emitTrace(b.ctx, TraceInfo{Operation: "SELECT", Table: b.table, Query: converted, Args: args, Duration: dur, Error: scanErr})
	if scanErr != nil && scanErr != sql.ErrNoRows {
		b.db.logError("SELECT", b.table, scanErr)
		return nil, scanErr
	}

	// Store in cache (only if found)
	if scanErr == nil && b.cacheTTL > 0 && !b.noCache && b.db.qCache != nil {
		key := cacheKey("first:"+query+b.table, args)
		b.db.qCache.set(key, reflect.ValueOf(dest).Elem().Interface(), b.cacheTTL)
	}

	qr := newQueryResult(converted, args, dur)
	return qr, scanErr
}

// Exec executes the current SELECT query and returns a QueryResult.
func (b *Builder) Exec() (*QueryResult, error) {
	query, args := b.buildSelect()

	start := time.Now()
	converted, stmt, stmtClose, err := b.db.prepareQuery(b.ctx, query)
	defer stmtClose()
	if err != nil {
		qErr := newQueryError("EXEC", b.table, converted, fmt.Errorf("prepare: %w", err))
		b.db.logError("EXEC", b.table, err)
		return nil, qErr
	}

	result, err := stmt.ExecContext(b.ctx, args...)
	dur := time.Since(start)
	b.db.logQuery(converted, args, dur)
	if err != nil {
		qErr := newQueryError("EXEC", b.table, converted, err)
		b.db.logError("EXEC", b.table, err)
		return nil, qErr
	}

	affected, _ := result.RowsAffected()
	lastID, _ := result.LastInsertId()
	return newExecQueryResult(converted, args, dur, affected, lastID), nil
}

// Insert inserts a single row and returns the result.
func (b *Builder) Insert(data map[string]interface{}) (*QueryResult, error) {
	// Run BeforeInsert hooks
	if err := b.db.runBeforeInsert(b.table, data); err != nil {
		return nil, fmt.Errorf("goqb: before insert hook: %w", err)
	}

	query, args, err := b.buildInsert(data)
	if err != nil {
		return nil, err
	}

	start := time.Now()
	converted, stmt, stmtClose, prepErr := b.db.prepareQuery(b.ctx, query)
	defer stmtClose()
	if prepErr != nil {
		qErr := newQueryError("INSERT", b.table, converted, fmt.Errorf("prepare: %w", prepErr))
		b.db.logError("INSERT", b.table, prepErr)
		return nil, qErr
	}

	result, execErr := stmt.ExecContext(b.ctx, args...)
	dur := time.Since(start)
	b.db.logQuery(converted, args, dur)
	b.db.emitTrace(b.ctx, TraceInfo{Operation: "INSERT", Table: b.table, Query: converted, Args: args, Duration: dur, Error: execErr})
	if execErr != nil {
		qErr := newQueryError("INSERT", b.table, converted, execErr)
		b.db.logError("INSERT", b.table, execErr)
		return nil, qErr
	}

	// Run AfterInsert hooks
	b.db.runAfterInsert(b.table, data)

	affected, _ := result.RowsAffected()
	lastID, _ := result.LastInsertId()
	return newExecQueryResult(converted, args, dur, affected, lastID), nil
}

// BulkInsert inserts multiple rows and returns the result.
func (b *Builder) BulkInsert(data []map[string]interface{}) (*QueryResult, error) {
	query, args, err := b.buildBulkInsert(data)
	if err != nil {
		return nil, err
	}

	start := time.Now()
	converted, stmt, stmtClose, prepErr := b.db.prepareQuery(b.ctx, query)
	defer stmtClose()
	if prepErr != nil {
		qErr := newQueryError("INSERT", b.table, converted, fmt.Errorf("prepare: %w", prepErr))
		b.db.logError("INSERT", b.table, prepErr)
		return nil, qErr
	}

	result, execErr := stmt.ExecContext(b.ctx, args...)
	dur := time.Since(start)
	b.db.logQuery(converted, args, dur)
	if execErr != nil {
		qErr := newQueryError("INSERT", b.table, converted, execErr)
		b.db.logError("INSERT", b.table, execErr)
		return nil, qErr
	}

	affected, _ := result.RowsAffected()
	lastID, _ := result.LastInsertId()
	return newExecQueryResult(converted, args, dur, affected, lastID), nil
}

// Update updates rows matching the current WHERE conditions.
func (b *Builder) Update(data map[string]interface{}) (*QueryResult, error) {
	// Run BeforeUpdate hooks
	if err := b.db.runBeforeUpdate(b.table, data); err != nil {
		return nil, fmt.Errorf("goqb: before update hook: %w", err)
	}

	query, args, err := b.buildUpdate(data)
	if err != nil {
		return nil, err
	}

	start := time.Now()
	converted, stmt, stmtClose, prepErr := b.db.prepareQuery(b.ctx, query)
	defer stmtClose()
	if prepErr != nil {
		qErr := newQueryError("UPDATE", b.table, converted, fmt.Errorf("prepare: %w", prepErr))
		b.db.logError("UPDATE", b.table, prepErr)
		return nil, qErr
	}

	result, execErr := stmt.ExecContext(b.ctx, args...)
	dur := time.Since(start)
	b.db.logQuery(converted, args, dur)
	b.db.emitTrace(b.ctx, TraceInfo{Operation: "UPDATE", Table: b.table, Query: converted, Args: args, Duration: dur, Error: execErr})
	if execErr != nil {
		qErr := newQueryError("UPDATE", b.table, converted, execErr)
		b.db.logError("UPDATE", b.table, execErr)
		return nil, qErr
	}

	// Run AfterUpdate hooks
	b.db.runAfterUpdate(b.table, data)

	affected, _ := result.RowsAffected()
	return newExecQueryResult(converted, args, dur, affected, 0), nil
}

// Delete deletes rows matching the current WHERE conditions.
func (b *Builder) Delete() (*QueryResult, error) {
	query, args := b.buildDelete()

	start := time.Now()
	converted, stmt, stmtClose, err := b.db.prepareQuery(b.ctx, query)
	defer stmtClose()
	if err != nil {
		qErr := newQueryError("DELETE", b.table, converted, fmt.Errorf("prepare: %w", err))
		b.db.logError("DELETE", b.table, err)
		return nil, qErr
	}

	result, execErr := stmt.ExecContext(b.ctx, args...)
	dur := time.Since(start)
	b.db.logQuery(converted, args, dur)
	b.db.emitTrace(b.ctx, TraceInfo{Operation: "DELETE", Table: b.table, Query: converted, Args: args, Duration: dur, Error: execErr})
	if execErr != nil {
		qErr := newQueryError("DELETE", b.table, converted, execErr)
		b.db.logError("DELETE", b.table, execErr)
		return nil, qErr
	}

	affected, _ := result.RowsAffected()
	return newExecQueryResult(converted, args, dur, affected, 0), nil
}

// UpdateBatch updates multiple rows atomically.
// Each map in data must contain the matchColumn key to identify which row to update.
// Other keys become SET assignments. Executed within a transaction.
//
// Example:
//
//	qb.Table("users").UpdateBatch([]map[string]interface{}{
//	    {"id": 1, "name": "Alice Updated"},
//	    {"id": 2, "name": "Bob Updated"},
//	}, "id")
func (b *Builder) UpdateBatch(data []map[string]interface{}, matchColumn string) (int64, error) {
	if len(data) == 0 {
		return 0, fmt.Errorf("%w: update batch", ErrEmptyData)
	}
	if !identifierRegex.MatchString(matchColumn) {
		return 0, fmt.Errorf("%w: %q", ErrUnsafeIdentifier, matchColumn)
	}

	tx, err := b.db.db.BeginTx(b.ctx, nil)
	if err != nil {
		return 0, fmt.Errorf("goqb: begin tx: %w", err)
	}

	var totalAffected int64

	for _, row := range data {
		matchVal, ok := row[matchColumn]
		if !ok {
			_ = tx.Rollback()
			return 0, fmt.Errorf("goqb: update batch: match column %q not found in data", matchColumn)
		}

		// Build SET clause (excluding match column)
		setCols := make([]string, 0, len(row)-1)
		for k := range row {
			if k == matchColumn {
				continue
			}
			if !identifierRegex.MatchString(k) {
				_ = tx.Rollback()
				return 0, fmt.Errorf("%w: %q", ErrUnsafeIdentifier, k)
			}
			setCols = append(setCols, k)
		}
		sortStrings(setCols)

		// Re-order args to match sorted columns
		sortedArgs := make([]interface{}, len(setCols))
		for i, col := range setCols {
			sortedArgs[i] = row[col]
		}

		var sb strings.Builder
		sb.WriteString("UPDATE ")
		sb.WriteString(b.table)
		sb.WriteString(" SET ")
		for i, col := range setCols {
			if i > 0 {
				sb.WriteString(", ")
			}
			sb.WriteString(col)
			sb.WriteString(" = ?")
		}
		sb.WriteString(" WHERE ")
		sb.WriteString(matchColumn)
		sb.WriteString(" = ?")

		query := sb.String()
		allArgs := append(sortedArgs, matchVal)

		converted := ReplacePlaceholders(query, b.db.dialect)
		result, execErr := tx.ExecContext(b.ctx, converted, allArgs...)
		if execErr != nil {
			_ = tx.Rollback()
			return 0, newQueryError("UPDATE_BATCH", b.table, converted, execErr)
		}

		affected, _ := result.RowsAffected()
		totalAffected += affected
	}

	if err := tx.Commit(); err != nil {
		return 0, fmt.Errorf("goqb: commit: %w", err)
	}

	return totalAffected, nil
}

// Upsert inserts a row or updates it on conflict.
// conflictColumns: columns defining the unique constraint.
// data: all column values to insert (and update on conflict).
func (b *Builder) Upsert(data map[string]interface{}, conflictColumns ...string) (*QueryResult, error) {
	if len(data) == 0 {
		return nil, fmt.Errorf("%w: upsert", ErrEmptyData)
	}
	if len(conflictColumns) == 0 {
		return nil, fmt.Errorf("goqb: upsert requires at least one conflict column")
	}

	// Build INSERT portion
	columns := make([]string, 0, len(data))
	for k := range data {
		if !identifierRegex.MatchString(k) {
			return nil, fmt.Errorf("%w: %q", ErrUnsafeIdentifier, k)
		}
		columns = append(columns, k)
	}
	sortStrings(columns)

	args := make([]interface{}, 0, len(columns))
	pholders := make([]string, len(columns))
	for i, col := range columns {
		args = append(args, data[col])
		pholders[i] = "?"
	}

	// Determine update columns (all except conflict columns)
	conflictSet := make(map[string]bool, len(conflictColumns))
	for _, c := range conflictColumns {
		conflictSet[c] = true
	}
	updateColumns := make([]string, 0, len(columns))
	for _, col := range columns {
		if !conflictSet[col] {
			updateColumns = append(updateColumns, col)
		}
	}

	// Build query
	upsertClause := b.db.dialect.UpsertSQL(b.table, columns, conflictColumns, updateColumns)

	query := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s) %s",
		b.table,
		strings.Join(columns, ", "),
		strings.Join(pholders, ", "),
		upsertClause,
	)

	start := time.Now()
	converted, stmt, stmtClose, err := b.db.prepareQuery(b.ctx, query)
	defer stmtClose()
	if err != nil {
		qErr := newQueryError("UPSERT", b.table, converted, fmt.Errorf("prepare: %w", err))
		b.db.logError("UPSERT", b.table, err)
		return nil, qErr
	}

	result, execErr := stmt.ExecContext(b.ctx, args...)
	dur := time.Since(start)
	b.db.logQuery(converted, args, dur)
	if execErr != nil {
		qErr := newQueryError("UPSERT", b.table, converted, execErr)
		b.db.logError("UPSERT", b.table, execErr)
		return nil, qErr
	}

	affected, _ := result.RowsAffected()
	lastID, _ := result.LastInsertId()
	return newExecQueryResult(converted, args, dur, affected, lastID), nil
}

// InsertReturning inserts a row and scans RETURNING columns into dest.
// Only supported on dialects where SupportsReturning() is true (e.g., PostgreSQL).
// returningCols: columns to return (e.g., "id", "created_at").
// dest: pointer to struct to scan the returned row into.
func (b *Builder) InsertReturning(data map[string]interface{}, dest interface{}, returningCols ...string) (*QueryResult, error) {
	if !b.db.dialect.SupportsReturning() {
		return nil, fmt.Errorf("goqb: INSERT RETURNING is not supported by dialect %q", b.db.dialect.Name())
	}

	query, args, err := b.buildInsert(data)
	if err != nil {
		return nil, err
	}

	// Validate RETURNING columns
	for _, col := range returningCols {
		if !identifierRegex.MatchString(col) {
			return nil, fmt.Errorf("%w: %q", ErrUnsafeIdentifier, col)
		}
	}

	// Append RETURNING clause
	query += " RETURNING " + strings.Join(returningCols, ", ")

	start := time.Now()
	converted, stmt, stmtClose, prepErr := b.db.prepareQuery(b.ctx, query)
	defer stmtClose()
	if prepErr != nil {
		qErr := newQueryError("INSERT_RETURNING", b.table, converted, fmt.Errorf("prepare: %w", prepErr))
		b.db.logError("INSERT_RETURNING", b.table, prepErr)
		return nil, qErr
	}

	rows, queryErr := stmt.QueryContext(b.ctx, args...)
	if queryErr != nil {
		qErr := newQueryError("INSERT_RETURNING", b.table, converted, fmt.Errorf("query: %w", queryErr))
		b.db.logError("INSERT_RETURNING", b.table, queryErr)
		return nil, qErr
	}
	defer rows.Close()

	scanErr := scanRow(rows, dest)
	dur := time.Since(start)
	b.db.logQuery(converted, args, dur)
	if scanErr != nil {
		b.db.logError("INSERT_RETURNING", b.table, scanErr)
		return nil, scanErr
	}
	return newQueryResult(converted, args, dur), nil
}

// FirstOrCreate finds the first matching record or creates it.
// It first tries to find a record matching the builder's WHERE conditions.
// If not found, it inserts the data and scans the new record into dest.
// dest must be a pointer to a struct.
//
// Example:
//
//	var user User
//	err := qb.Table("users").Where("email = ?", "alice@test.com").
//	    FirstOrCreate(&user, map[string]interface{}{"email": "alice@test.com", "name": "Alice"})
func (b *Builder) FirstOrCreate(dest interface{}, data map[string]interface{}) error {
	// Try to find first
	_, err := b.First(dest)
	if err == nil {
		return nil // Found
	}
	if err != sql.ErrNoRows {
		return err // Real error
	}

	// Record not found, so insert it
	_, insertErr := newBuilder(b.db, b.ctx).Table(b.table).Insert(data)
	if insertErr != nil {
		return insertErr
	}

	// Re-query to fill dest with actual DB values (including defaults, auto-increment)
	_, reErr := newBuilder(b.db, b.ctx).Table(b.table).
		Apply(func(nb *Builder) *Builder {
			nb.wheres = b.wheres
			return nb
		}).First(dest)
	return reErr
}

// FirstOrInit finds the first matching record or initializes dest from defaults.
// Unlike FirstOrCreate, this does NOT insert into the database.
// dest must be a pointer to a struct.
//
// Example:
//
//	var user User
//	err := qb.Table("users").Where("email = ?", "alice@test.com").
//	    FirstOrInit(&user, map[string]interface{}{"email": "alice@test.com", "name": "Alice"})
func (b *Builder) FirstOrInit(dest interface{}, defaults map[string]interface{}) error {
	_, err := b.First(dest)
	if err == nil {
		return nil // Found
	}
	if err != sql.ErrNoRows {
		return err // Real error
	}

	// Record not found, so initialize dest from defaults using reflection
	return initStructFromMap(dest, defaults)
}

// initStructFromMap sets struct fields from a map using db tags.
func initStructFromMap(dest interface{}, data map[string]interface{}) error {
	destVal := reflect.ValueOf(dest)
	if destVal.Kind() != reflect.Ptr || destVal.Elem().Kind() != reflect.Struct {
		return fmt.Errorf("%w: must be pointer to struct", ErrInvalidDest)
	}

	elemVal := destVal.Elem()
	elemType := elemVal.Type()
	fieldMap := buildFieldMap(elemType)

	for col, val := range data {
		idx, ok := fieldMap[col]
		if !ok {
			continue
		}
		field := elemVal.Field(idx)
		if field.CanSet() {
			v := reflect.ValueOf(val)
			if v.Type().ConvertibleTo(field.Type()) {
				field.Set(v.Convert(field.Type()))
			}
		}
	}
	return nil
}
