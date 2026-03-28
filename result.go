package goqb

import "time"

// QueryResult holds metadata about an executed query.
// It is returned by every execution method, providing thread-safe,
// per-call query introspection without global mutable state.
//
// Example:
//
//	result, err := qb.Table("users").Where("id = ?", 1).First(&user)
//	fmt.Println(result.SQL())  // SELECT * FROM users WHERE id = ? LIMIT 1
//	fmt.Println(result.Args()) // [1]
type QueryResult struct {
	query        string
	args         []interface{}
	rowsAffected int64
	lastInsertID int64
	duration     time.Duration
}

// SQL returns the parameterized SQL query that was executed.
// Placeholders remain intact and user input is never interpolated.
func (r *QueryResult) SQL() string {
	if r == nil {
		return ""
	}
	return r.query
}

// Args returns the bind arguments used with the query.
func (r *QueryResult) Args() []interface{} {
	if r == nil {
		return nil
	}
	return r.args
}

// RowsAffected returns the number of rows affected by the query.
// For SELECT queries, this is 0.
func (r *QueryResult) RowsAffected() int64 {
	if r == nil {
		return 0
	}
	return r.rowsAffected
}

// LastInsertId returns the last inserted row ID (for INSERT operations).
// Returns 0 for non-insert operations.
func (r *QueryResult) LastInsertId() int64 {
	if r == nil {
		return 0
	}
	return r.lastInsertID
}

// Duration returns how long the query took to execute.
func (r *QueryResult) Duration() time.Duration {
	if r == nil {
		return 0
	}
	return r.duration
}

// newQueryResult builds a QueryResult from query metadata.
func newQueryResult(query string, args []interface{}, dur time.Duration) *QueryResult {
	return &QueryResult{
		query:    query,
		args:     args,
		duration: dur,
	}
}

// newExecQueryResult builds a QueryResult from an sql.Result.
func newExecQueryResult(query string, args []interface{}, dur time.Duration, affected, lastID int64) *QueryResult {
	return &QueryResult{
		query:        query,
		args:         args,
		duration:     dur,
		rowsAffected: affected,
		lastInsertID: lastID,
	}
}
