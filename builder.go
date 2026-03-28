package goqb

import (
	"context"
	"database/sql"
	"fmt"
	"strconv"
	"strings"
	"time"
)

// whereClause holds a single WHERE condition.
type whereClause struct {
	condition string
	args      []interface{}
	or        bool
}

// orderByClause holds a single ORDER BY directive.
type orderByClause struct {
	column    string
	direction string
}

// joinClause holds a single JOIN directive.
type joinClause struct {
	joinType  string // INNER JOIN, LEFT JOIN, RIGHT JOIN, CROSS JOIN
	table     string
	condition string
	args      []interface{}
}

// Builder constructs SQL queries with a fluent API.
type Builder struct {
	db       *DB
	ctx      context.Context
	table    string
	selects  []string
	joins    []joinClause
	wheres   []whereClause
	orders   []orderByClause
	groups   []string
	havings  []whereClause
	limit    int
	offset   int
	hasLim   bool
	hasOff   bool
	cacheTTL time.Duration // >0 = cache result for this duration
	noCache  bool          // true = bypass cache even if TTL set
}

// newBuilder creates a new Builder bound to the given DB and context.
func newBuilder(db *DB, ctx context.Context) *Builder {
	return &Builder{
		db:  db,
		ctx: ctx,
	}
}

// Table sets the table name for the query.
func (b *Builder) Table(name string) *Builder {
	b.table = name
	return b
}

// From is an alias for Table.
func (b *Builder) From(name string) *Builder {
	return b.Table(name)
}

// Select specifies the columns to select. Defaults to "*" if not called.
func (b *Builder) Select(columns ...string) *Builder {
	b.selects = append(b.selects, columns...)
	return b
}

// Cache enables query result caching for this query with the given TTL.
// Requires WithQueryCache(true) to be set on the DB instance.
// Only affects read operations (Get, First, Count).
//
// Example:
//
//	qb.Table("users").Cache(5 * time.Minute).Get(&users)
func (b *Builder) Cache(ttl time.Duration) *Builder {
	b.cacheTTL = ttl
	return b
}

// NoCache explicitly bypasses the query result cache for this query.
// Useful when you need fresh data even if caching is configured.
func (b *Builder) NoCache() *Builder {
	b.noCache = true
	return b
}

// Where adds a WHERE condition with AND conjunction.
func (b *Builder) Where(condition string, args ...interface{}) *Builder {
	b.wheres = append(b.wheres, whereClause{
		condition: condition,
		args:      args,
		or:        false,
	})
	return b
}

// OrWhere adds a WHERE condition with OR conjunction.
func (b *Builder) OrWhere(condition string, args ...interface{}) *Builder {
	b.wheres = append(b.wheres, whereClause{
		condition: condition,
		args:      args,
		or:        true,
	})
	return b
}

// WhereIn adds a WHERE column IN (...) condition.
func (b *Builder) WhereIn(column string, values ...interface{}) *Builder {
	if len(values) == 0 {
		return b
	}
	if !identifierRegex.MatchString(column) {
		return b
	}
	placeholders := make([]string, len(values))
	for i := range values {
		placeholders[i] = "?"
	}
	condition := fmt.Sprintf("%s IN (%s)", column, strings.Join(placeholders, ", "))
	b.wheres = append(b.wheres, whereClause{
		condition: condition,
		args:      values,
		or:        false,
	})
	return b
}

// WhereNotIn adds a WHERE column NOT IN (...) condition.
func (b *Builder) WhereNotIn(column string, values ...interface{}) *Builder {
	if len(values) == 0 {
		return b
	}
	if !identifierRegex.MatchString(column) {
		return b
	}
	placeholders := make([]string, len(values))
	for i := range values {
		placeholders[i] = "?"
	}
	condition := fmt.Sprintf("%s NOT IN (%s)", column, strings.Join(placeholders, ", "))
	b.wheres = append(b.wheres, whereClause{
		condition: condition,
		args:      values,
		or:        false,
	})
	return b
}

// OrderBy adds an ORDER BY clause.
// Direction should be "ASC" or "DESC" (defaults to "ASC").
func (b *Builder) OrderBy(column, direction string) *Builder {
	if !identifierRegex.MatchString(column) {
		return b
	}
	dir := strings.ToUpper(strings.TrimSpace(direction))
	if dir != "DESC" {
		dir = "ASC"
	}
	b.orders = append(b.orders, orderByClause{column: column, direction: dir})
	return b
}

// GroupBy adds GROUP BY columns.
func (b *Builder) GroupBy(columns ...string) *Builder {
	for _, col := range columns {
		if identifierRegex.MatchString(col) {
			b.groups = append(b.groups, col)
		}
	}
	return b
}

// Limit sets the maximum number of rows to return.
func (b *Builder) Limit(n int) *Builder {
	b.limit = n
	b.hasLim = true
	return b
}

// Offset sets the number of rows to skip.
func (b *Builder) Offset(n int) *Builder {
	b.offset = n
	b.hasOff = true
	return b
}

// --- SQL Building Methods ---
// --- Join methods ---

// Join adds an INNER JOIN clause.
func (b *Builder) Join(table, condition string, args ...interface{}) *Builder {
	b.joins = append(b.joins, joinClause{joinType: "INNER JOIN", table: table, condition: condition, args: args})
	return b
}

// LeftJoin adds a LEFT JOIN clause.
func (b *Builder) LeftJoin(table, condition string, args ...interface{}) *Builder {
	b.joins = append(b.joins, joinClause{joinType: "LEFT JOIN", table: table, condition: condition, args: args})
	return b
}

// RightJoin adds a RIGHT JOIN clause.
func (b *Builder) RightJoin(table, condition string, args ...interface{}) *Builder {
	b.joins = append(b.joins, joinClause{joinType: "RIGHT JOIN", table: table, condition: condition, args: args})
	return b
}

// CrossJoin adds a CROSS JOIN clause (no condition).
func (b *Builder) CrossJoin(table string) *Builder {
	b.joins = append(b.joins, joinClause{joinType: "CROSS JOIN", table: table})
	return b
}

// Having adds a HAVING condition (used with GROUP BY).
func (b *Builder) Having(condition string, args ...interface{}) *Builder {
	b.havings = append(b.havings, whereClause{condition: condition, args: args})
	return b
}

// buildSelect builds a SELECT query string and its arguments.
func (b *Builder) buildSelect() (string, []interface{}) {
	var sb strings.Builder

	// Pre-allocate estimated capacity for args
	argCap := 0
	for _, w := range b.wheres {
		argCap += len(w.args)
	}
	args := make([]interface{}, 0, argCap)

	// SELECT
	sb.WriteString("SELECT ")
	if len(b.selects) == 0 {
		sb.WriteByte('*')
	} else {
		sb.WriteString(strings.Join(b.selects, ", "))
	}

	// FROM
	sb.WriteString(" FROM ")
	sb.WriteString(b.table)

	// JOINS
	args = b.writeJoinClauses(&sb, args)

	// WHERE
	args = b.writeWhereClauses(&sb, args)

	// GROUP BY
	if len(b.groups) > 0 {
		sb.WriteString(" GROUP BY ")
		sb.WriteString(strings.Join(b.groups, ", "))
	}

	// HAVING
	args = b.writeHavingClauses(&sb, args)

	// ORDER BY
	b.writeOrderClauses(&sb)

	// LIMIT
	if b.hasLim {
		sb.WriteString(" LIMIT ")
		sb.WriteString(strconv.Itoa(b.limit))
	}

	// OFFSET
	if b.hasOff {
		sb.WriteString(" OFFSET ")
		sb.WriteString(strconv.Itoa(b.offset))
	}

	return sb.String(), args
}

func (b *Builder) writeJoinClauses(sb *strings.Builder, args []interface{}) []interface{} {
	for _, j := range b.joins {
		sb.WriteByte(' ')
		sb.WriteString(j.joinType)
		sb.WriteByte(' ')
		sb.WriteString(j.table)
		if j.condition != "" {
			sb.WriteString(" ON ")
			sb.WriteString(j.condition)
		}
		args = append(args, j.args...)
	}
	return args
}

func (b *Builder) writeWhereClauses(sb *strings.Builder, args []interface{}) []interface{} {
	if len(b.wheres) == 0 {
		return args
	}
	sb.WriteString(" WHERE ")
	for i, w := range b.wheres {
		if i > 0 {
			if w.or {
				sb.WriteString(" OR ")
			} else {
				sb.WriteString(" AND ")
			}
		}
		sb.WriteString(w.condition)
		args = append(args, w.args...)
	}
	return args
}

func (b *Builder) writeHavingClauses(sb *strings.Builder, args []interface{}) []interface{} {
	if len(b.havings) == 0 {
		return args
	}
	sb.WriteString(" HAVING ")
	for i, h := range b.havings {
		if i > 0 {
			sb.WriteString(" AND ")
		}
		sb.WriteString(h.condition)
		args = append(args, h.args...)
	}
	return args
}

func (b *Builder) writeOrderClauses(sb *strings.Builder) {
	if len(b.orders) == 0 {
		return
	}
	sb.WriteString(" ORDER BY ")
	for i, o := range b.orders {
		if i > 0 {
			sb.WriteString(", ")
		}
		sb.WriteString(o.column)
		sb.WriteByte(' ')
		sb.WriteString(o.direction)
	}
}

// buildInsert builds an INSERT query string and its arguments.
func (b *Builder) buildInsert(data map[string]interface{}) (string, []interface{}, error) {
	if len(data) == 0 {
		return "", nil, fmt.Errorf("%w: insert", ErrEmptyData)
	}

	columns := make([]string, 0, len(data))
	args := make([]interface{}, 0, len(data))
	placeholders := make([]string, 0, len(data))

	// Sort keys for deterministic output
	for k := range data {
		if !identifierRegex.MatchString(k) {
			return "", nil, fmt.Errorf("%w: %q", ErrUnsafeIdentifier, k)
		}
		columns = append(columns, k)
	}
	sortStrings(columns)

	for _, col := range columns {
		args = append(args, data[col])
		placeholders = append(placeholders, "?")
	}

	query := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)",
		b.table,
		strings.Join(columns, ", "),
		strings.Join(placeholders, ", "),
	)

	return query, args, nil
}

// buildBulkInsert builds a bulk INSERT query with multiple value rows.
func (b *Builder) buildBulkInsert(data []map[string]interface{}) (string, []interface{}, error) {
	if len(data) == 0 {
		return "", nil, fmt.Errorf("%w: bulk insert", ErrEmptyData)
	}

	// Extract and sort columns from first row for consistent ordering
	columns := make([]string, 0, len(data[0]))
	for k := range data[0] {
		if !identifierRegex.MatchString(k) {
			return "", nil, fmt.Errorf("%w: %q", ErrUnsafeIdentifier, k)
		}
		columns = append(columns, k)
	}
	sortStrings(columns)

	var args []interface{}
	valueGroups := make([]string, 0, len(data))

	for _, row := range data {
		placeholders := make([]string, len(columns))
		for i, col := range columns {
			placeholders[i] = "?"
			args = append(args, row[col])
		}
		valueGroups = append(valueGroups, "("+strings.Join(placeholders, ", ")+")")
	}

	query := fmt.Sprintf("INSERT INTO %s (%s) VALUES %s",
		b.table,
		strings.Join(columns, ", "),
		strings.Join(valueGroups, ", "),
	)

	return query, args, nil
}

// buildUpdate builds an UPDATE query string and its arguments.
func (b *Builder) buildUpdate(data map[string]interface{}) (string, []interface{}, error) {
	if len(data) == 0 {
		return "", nil, fmt.Errorf("%w: update", ErrEmptyData)
	}

	columns := make([]string, 0, len(data))
	for k := range data {
		if !identifierRegex.MatchString(k) {
			return "", nil, fmt.Errorf("%w: %q", ErrUnsafeIdentifier, k)
		}
		columns = append(columns, k)
	}
	sortStrings(columns)

	setClauses := make([]string, len(columns))
	args := make([]interface{}, 0, len(columns))
	for i, col := range columns {
		setClauses[i] = col + " = ?"
		args = append(args, data[col])
	}

	var sb strings.Builder
	sb.WriteString("UPDATE ")
	sb.WriteString(b.table)
	sb.WriteString(" SET ")
	sb.WriteString(strings.Join(setClauses, ", "))

	// WHERE
	if len(b.wheres) > 0 {
		sb.WriteString(" WHERE ")
		for i, w := range b.wheres {
			if i > 0 {
				if w.or {
					sb.WriteString(" OR ")
				} else {
					sb.WriteString(" AND ")
				}
			}
			sb.WriteString(w.condition)
			args = append(args, w.args...)
		}
	}

	return sb.String(), args, nil
}

// buildDelete builds a DELETE query string and its arguments.
func (b *Builder) buildDelete() (string, []interface{}) {
	var sb strings.Builder
	var args []interface{}

	sb.WriteString("DELETE FROM ")
	sb.WriteString(b.table)

	// WHERE
	if len(b.wheres) > 0 {
		sb.WriteString(" WHERE ")
		for i, w := range b.wheres {
			if i > 0 {
				if w.or {
					sb.WriteString(" OR ")
				} else {
					sb.WriteString(" AND ")
				}
			}
			sb.WriteString(w.condition)
			args = append(args, w.args...)
		}
	}

	return sb.String(), args
}

// sortStrings sorts a slice of strings in place (simple insertion sort to avoid import).
func sortStrings(s []string) {
	for i := 1; i < len(s); i++ {
		key := s[i]
		j := i - 1
		for j >= 0 && s[j] > key {
			s[j+1] = s[j]
			j--
		}
		s[j+1] = key
	}
}

// --- Aggregation, Composition & Helpers ---

// aggregate executes a SELECT fn(column) query and returns the float64 result.
// Returns 0 if the result is NULL (e.g., empty table).
func (b *Builder) aggregate(fn, column string) (float64, error) {
	origSelects := b.selects
	b.selects = []string{fn + "(" + column + ")"}

	query, args := b.buildSelect()
	b.selects = origSelects

	start := time.Now()
	converted, stmt, stmtClose, err := b.db.prepareQuery(b.ctx, query)
	defer stmtClose()
	if err != nil {
		qErr := newQueryError(fn, b.table, converted, fmt.Errorf("prepare: %w", err))
		b.db.logError(fn, b.table, err)
		return 0, qErr
	}

	var result sql.NullFloat64
	row := stmt.QueryRowContext(b.ctx, args...)
	if err := row.Scan(&result); err != nil {
		b.db.logQuery(converted, args, time.Since(start))
		qErr := newQueryError(fn, b.table, converted, err)
		b.db.logError(fn, b.table, err)
		return 0, qErr
	}

	b.db.logQuery(converted, args, time.Since(start))
	return result.Float64, nil
}

// Sum returns the SUM of the given column.
func (b *Builder) Sum(column string) (float64, error) {
	return b.aggregate("SUM", column)
}

// Avg returns the AVG of the given column.
func (b *Builder) Avg(column string) (float64, error) {
	return b.aggregate("AVG", column)
}

// Min returns the MIN of the given column.
func (b *Builder) Min(column string) (float64, error) {
	return b.aggregate("MIN", column)
}

// Max returns the MAX of the given column.
func (b *Builder) Max(column string) (float64, error) {
	return b.aggregate("MAX", column)
}

// Scope is a reusable query modifier function.
// Use with Apply() for composable query building.
type Scope func(*Builder) *Builder

// Apply applies one or more Scope functions to the builder.
func (b *Builder) Apply(scopes ...Scope) *Builder {
	for _, scope := range scopes {
		b = scope(b)
	}
	return b
}

// When conditionally applies a Scope only if the condition is true.
func (b *Builder) When(condition bool, fn Scope) *Builder {
	if condition {
		return fn(b)
	}
	return b
}

// ToSQL returns the SELECT SQL query and arguments without executing.
func (b *Builder) ToSQL() (string, []interface{}) {
	return b.buildSelect()
}

// DryRun returns the SQL query and arguments without executing.
func (b *Builder) DryRun() (string, []interface{}) {
	return b.buildSelect()
}

// Explain executes EXPLAIN on the current query and returns the query plan.
func (b *Builder) Explain() (string, error) {
	query, args := b.buildSelect()
	explainQuery := "EXPLAIN " + query

	start := time.Now()
	converted, stmt, stmtClose, err := b.db.prepareQuery(b.ctx, explainQuery)
	defer stmtClose()
	if err != nil {
		return "", newQueryError("EXPLAIN", b.table, converted, fmt.Errorf("prepare: %w", err))
	}

	rows, err := stmt.QueryContext(b.ctx, args...)
	if err != nil {
		return "", newQueryError("EXPLAIN", b.table, converted, fmt.Errorf("query: %w", err))
	}
	defer rows.Close()

	columns, err := rows.Columns()
	if err != nil {
		return "", fmt.Errorf("goqb: explain columns: %w", err)
	}

	var result strings.Builder
	for i, col := range columns {
		if i > 0 {
			result.WriteByte('\t')
		}
		result.WriteString(col)
	}
	result.WriteByte('\n')

	scanDest := make([]interface{}, len(columns))
	scanVals := make([]sql.NullString, len(columns))
	for i := range scanDest {
		scanDest[i] = &scanVals[i]
	}

	for rows.Next() {
		if err := rows.Scan(scanDest...); err != nil {
			return "", fmt.Errorf("goqb: explain scan: %w", err)
		}
		for i, v := range scanVals {
			if i > 0 {
				result.WriteByte('\t')
			}
			if v.Valid {
				result.WriteString(v.String)
			} else {
				result.WriteString("NULL")
			}
		}
		result.WriteByte('\n')
	}

	b.db.logQuery(converted, args, time.Since(start))
	return result.String(), rows.Err()
}

// Count executes a SELECT COUNT(*) query and returns the count.
func (b *Builder) Count() (int64, error) {
	origSelects := b.selects
	b.selects = []string{"COUNT(*)"}

	query, args := b.buildSelect()
	b.selects = origSelects

	start := time.Now()
	converted, stmt, stmtClose, err := b.db.prepareQuery(b.ctx, query)
	defer stmtClose()
	if err != nil {
		qErr := newQueryError("COUNT", b.table, converted, fmt.Errorf("prepare: %w", err))
		b.db.logError("COUNT", b.table, err)
		return 0, qErr
	}

	var count int64
	row := stmt.QueryRowContext(b.ctx, args...)
	if err := row.Scan(&count); err != nil {
		b.db.logQuery(converted, args, time.Since(start))
		qErr := newQueryError("COUNT", b.table, converted, err)
		b.db.logError("COUNT", b.table, err)
		return 0, qErr
	}

	b.db.logQuery(converted, args, time.Since(start))
	return count, nil
}

// Exists checks if any rows match the current query conditions.
func (b *Builder) Exists() (bool, error) {
	count, err := b.Count()
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

// Pluck retrieves a single column's values and scans into a slice.
func (b *Builder) Pluck(column string, dest interface{}) error {
	origSelects := b.selects
	b.selects = []string{column}

	query, args := b.buildSelect()
	b.selects = origSelects

	start := time.Now()
	converted, stmt, stmtClose, err := b.db.prepareQuery(b.ctx, query)
	defer stmtClose()
	if err != nil {
		qErr := newQueryError("SELECT", b.table, converted, fmt.Errorf("prepare: %w", err))
		b.db.logError("SELECT", b.table, err)
		return qErr
	}

	rows, err := stmt.QueryContext(b.ctx, args...)
	if err != nil {
		qErr := newQueryError("SELECT", b.table, converted, fmt.Errorf("query: %w", err))
		b.db.logError("SELECT", b.table, err)
		return qErr
	}
	defer rows.Close()

	scanErr := scanColumn(rows, dest)
	b.db.logQuery(converted, args, time.Since(start))
	if scanErr != nil {
		b.db.logError("SELECT", b.table, scanErr)
	}
	return scanErr
}

// scanColumn scans a single column into a slice.
func scanColumn(rows *sql.Rows, dest interface{}) error {
	switch d := dest.(type) {
	case *[]string:
		for rows.Next() {
			var v string
			if err := rows.Scan(&v); err != nil {
				return fmt.Errorf("goqb: scan column error: %w", err)
			}
			*d = append(*d, v)
		}
	case *[]int64:
		for rows.Next() {
			var v int64
			if err := rows.Scan(&v); err != nil {
				return fmt.Errorf("goqb: scan column error: %w", err)
			}
			*d = append(*d, v)
		}
	case *[]int:
		for rows.Next() {
			var v int
			if err := rows.Scan(&v); err != nil {
				return fmt.Errorf("goqb: scan column error: %w", err)
			}
			*d = append(*d, v)
		}
	case *[]float64:
		for rows.Next() {
			var v float64
			if err := rows.Scan(&v); err != nil {
				return fmt.Errorf("goqb: scan column error: %w", err)
			}
			*d = append(*d, v)
		}
	default:
		return fmt.Errorf("%w: pluck dest must be *[]string, *[]int64, *[]int, or *[]float64, got %T", ErrInvalidDest, dest)
	}
	return rows.Err()
}
