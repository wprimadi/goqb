package goqb

import (
	"context"
	"database/sql"
	"sync"
)

// stmtCache provides a concurrent-safe cache for prepared statements.
// It uses sync.Map for lock-free reads on the hot path.
type stmtCache struct {
	stmts sync.Map // map[string]*sql.Stmt
}

// getOrPrepare returns a cached prepared statement or creates one.
func (c *stmtCache) getOrPrepare(ctx context.Context, db *sql.DB, query string) (*sql.Stmt, error) {
	if v, ok := c.stmts.Load(query); ok {
		return v.(*sql.Stmt), nil
	}

	stmt, err := db.PrepareContext(ctx, query)
	if err != nil {
		return nil, err
	}

	// Store-or-load to handle concurrent preparation of the same query.
	// If another goroutine prepared first, close ours and use theirs.
	if existing, loaded := c.stmts.LoadOrStore(query, stmt); loaded {
		stmt.Close()
		return existing.(*sql.Stmt), nil
	}

	return stmt, nil
}

// close closes all cached prepared statements.
func (c *stmtCache) close() {
	c.stmts.Range(func(key, value interface{}) bool {
		if stmt, ok := value.(*sql.Stmt); ok {
			stmt.Close()
		}
		c.stmts.Delete(key)
		return true
	})
}
