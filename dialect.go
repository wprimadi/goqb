package goqb

import "strings"

// Dialect abstracts database-specific SQL syntax differences.
type Dialect interface {
	// Name returns the dialect name (e.g., "mysql", "postgres", "sqlite").
	Name() string

	// Placeholder returns the parameter placeholder for the given 1-based index.
	// MySQL/SQLite: "?" (index ignored), PostgreSQL: "$1", "$2", etc.
	Placeholder(index int) string

	// Quote wraps an identifier (table/column name) with the appropriate quote character.
	// MySQL: `name`, PostgreSQL/SQLite: "name"
	Quote(identifier string) string

	// SupportsReturning reports whether INSERT ... RETURNING is supported.
	SupportsReturning() bool

	// UpsertSQL generates the upsert clause for the dialect.
	// columns: all columns being inserted.
	// conflictColumns: columns that define the conflict (e.g., primary key).
	// updateColumns: columns to update on conflict.
	UpsertSQL(table string, columns, conflictColumns, updateColumns []string) string
}

// ReplacePlaceholders converts all "?" in a query to dialect-specific placeholders.
// This is used internally to convert queries built with "?" to PostgreSQL "$N" style.
func ReplacePlaceholders(query string, d Dialect) string {
	if d.Placeholder(1) == "?" {
		return query
	}

	var sb strings.Builder
	sb.Grow(len(query) + 16)
	idx := 1
	for i := 0; i < len(query); i++ {
		if query[i] == '?' {
			sb.WriteString(d.Placeholder(idx))
			idx++
		} else {
			sb.WriteByte(query[i])
		}
	}
	return sb.String()
}
