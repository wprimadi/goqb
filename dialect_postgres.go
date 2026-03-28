package goqb

import (
	"strconv"
	"strings"
)

// PostgresDialect implements the Dialect interface for PostgreSQL.
type PostgresDialect struct{}

// DialectPostgres is a ready-to-use PostgreSQL dialect instance.
var DialectPostgres Dialect = PostgresDialect{}

func (PostgresDialect) Name() string { return "postgres" }

func (PostgresDialect) Placeholder(index int) string {
	return "$" + strconv.Itoa(index)
}

func (PostgresDialect) Quote(identifier string) string {
	return `"` + identifier + `"`
}

func (PostgresDialect) SupportsReturning() bool { return true }

func (PostgresDialect) UpsertSQL(table string, columns, conflictColumns, updateColumns []string) string {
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

	// SET col = EXCLUDED.col
	for i, col := range updateColumns {
		if i > 0 {
			sb.WriteString(", ")
		}
		sb.WriteByte('"')
		sb.WriteString(col)
		sb.WriteString(`" = EXCLUDED."`)
		sb.WriteString(col)
		sb.WriteByte('"')
	}

	return sb.String()
}
