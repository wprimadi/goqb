package goqb

import "strings"

// SQLiteDialect implements the Dialect interface for SQLite.
type SQLiteDialect struct{}

// DialectSQLite is a ready-to-use SQLite dialect instance.
var DialectSQLite Dialect = SQLiteDialect{}

func (SQLiteDialect) Name() string { return "sqlite" }

func (SQLiteDialect) Placeholder(_ int) string { return "?" }

func (SQLiteDialect) Quote(identifier string) string {
	return `"` + identifier + `"`
}

func (SQLiteDialect) SupportsReturning() bool { return false }

func (SQLiteDialect) UpsertSQL(table string, columns, conflictColumns, updateColumns []string) string {
	var sb strings.Builder

	// ON CONFLICT (col1, col2)
	sb.WriteString("ON CONFLICT (")
	for i, col := range conflictColumns {
		if i > 0 {
			sb.WriteString(", ")
		}
		sb.WriteByte('"')
		sb.WriteString(col)
		sb.WriteByte('"')
	}
	sb.WriteString(") DO UPDATE SET ")

	// SET col = excluded.col
	for i, col := range updateColumns {
		if i > 0 {
			sb.WriteString(", ")
		}
		sb.WriteByte('"')
		sb.WriteString(col)
		sb.WriteString(`" = excluded."`)
		sb.WriteString(col)
		sb.WriteByte('"')
	}

	return sb.String()
}
