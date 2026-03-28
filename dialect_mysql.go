package goqb

import "strings"

// MySQLDialect implements the Dialect interface for MySQL/MariaDB.
type MySQLDialect struct{}

// DialectMySQL is a ready-to-use MySQL dialect instance.
var DialectMySQL Dialect = MySQLDialect{}

func (MySQLDialect) Name() string { return "mysql" }

func (MySQLDialect) Placeholder(_ int) string { return "?" }

func (MySQLDialect) Quote(identifier string) string {
	return "`" + identifier + "`"
}

func (MySQLDialect) SupportsReturning() bool { return false }

func (MySQLDialect) UpsertSQL(table string, columns, conflictColumns, updateColumns []string) string {
	var sb strings.Builder
	sb.WriteString("ON DUPLICATE KEY UPDATE ")
	for i, col := range updateColumns {
		if i > 0 {
			sb.WriteString(", ")
		}
		sb.WriteString("`")
		sb.WriteString(col)
		sb.WriteString("` = VALUES(`")
		sb.WriteString(col)
		sb.WriteString("`)")
	}
	return sb.String()
}
