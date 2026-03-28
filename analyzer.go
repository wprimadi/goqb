package goqb

import "strings"

// WarningLevel indicates the severity of a query warning.
type WarningLevel int

const (
	// WarnInfo is an informational suggestion.
	WarnInfo WarningLevel = iota
	// WarnLow is a low-severity warning.
	WarnLow
	// WarnMedium is a medium-severity warning.
	WarnMedium
	// WarnHigh is a high-severity warning (potential data loss).
	WarnHigh
)

// String returns the warning level name.
func (w WarningLevel) String() string {
	switch w {
	case WarnInfo:
		return "INFO"
	case WarnLow:
		return "LOW"
	case WarnMedium:
		return "MEDIUM"
	case WarnHigh:
		return "HIGH"
	default:
		return "UNKNOWN"
	}
}

// Warning represents a potential issue detected in a query.
type Warning struct {
	Level      WarningLevel
	Message    string
	Suggestion string
}

// Analyze inspects the current builder state and returns a list of warnings
// about potential query issues. This is useful for development-time checks.
func (b *Builder) Analyze() []Warning {
	var warnings []Warning

	// Check: SELECT * (no explicit columns)
	if len(b.selects) == 0 {
		warnings = append(warnings, Warning{
			Level:      WarnLow,
			Message:    "SELECT * used, all columns will be fetched",
			Suggestion: "Use Select() to specify only needed columns for better performance",
		})
	}

	// Check: No table
	if b.table == "" {
		warnings = append(warnings, Warning{
			Level:      WarnHigh,
			Message:    "No table specified",
			Suggestion: "Call Table() before executing the query",
		})
	}

	// Check: No WHERE on what looks like it could be UPDATE/DELETE context
	// We check the builder state, not the operation. The caller decides.
	if len(b.wheres) == 0 && b.table != "" {
		warnings = append(warnings, Warning{
			Level:      WarnMedium,
			Message:    "Query has no WHERE clause",
			Suggestion: "Add Where() conditions to avoid operating on all rows",
		})
	}

	// Check: No LIMIT on query
	if !b.hasLim && len(b.wheres) == 0 {
		warnings = append(warnings, Warning{
			Level:      WarnLow,
			Message:    "No LIMIT clause, this may return too many rows",
			Suggestion: "Add Limit() to constrain result size",
		})
	}

	// Check: OFFSET without LIMIT
	if b.hasOff && !b.hasLim {
		warnings = append(warnings, Warning{
			Level:      WarnMedium,
			Message:    "OFFSET used without LIMIT",
			Suggestion: "Add Limit() when using Offset() for predictable pagination",
		})
	}

	// Check: GROUP BY without HAVING or aggregate in SELECT
	if len(b.groups) > 0 && len(b.selects) == 0 {
		warnings = append(warnings, Warning{
			Level:      WarnLow,
			Message:    "GROUP BY with SELECT * may produce misleading grouped results",
			Suggestion: "Use Select() with aggregate functions when using GroupBy()",
		})
	}

	// Check: JOIN without SELECT columns (likely returns ambiguous *)
	if len(b.joins) > 0 && len(b.selects) == 0 {
		warnings = append(warnings, Warning{
			Level:      WarnMedium,
			Message:    "JOIN with SELECT * may cause ambiguous column names",
			Suggestion: "Use Select() with table-qualified columns (e.g., users.id) in JOIN queries",
		})
	}

	// Check: Multiple ORs without grouping (potential logic error)
	orCount := 0
	andCount := 0
	for _, w := range b.wheres {
		if w.or {
			orCount++
		} else {
			andCount++
		}
	}
	if orCount > 0 && andCount > 1 {
		warnings = append(warnings, Warning{
			Level:      WarnInfo,
			Message:    "Mixed AND/OR conditions without explicit grouping",
			Suggestion: "Consider using parenthesized raw WHERE for complex logic",
		})
	}

	// Check: Large IN clause (performance concern)
	for _, w := range b.wheres {
		if strings.Contains(w.condition, " IN (") && len(w.args) > 100 {
			warnings = append(warnings, Warning{
				Level:      WarnMedium,
				Message:    "Large IN clause with 100+ values may impact performance",
				Suggestion: "Consider using a temporary table or subquery for large value sets",
			})
		}
	}

	return warnings
}

// AnalyzeInsert checks an INSERT data map for potential issues.
func AnalyzeInsert(data map[string]interface{}) []Warning {
	var warnings []Warning

	if len(data) == 0 {
		warnings = append(warnings, Warning{
			Level:      WarnHigh,
			Message:    "INSERT with empty data",
			Suggestion: "Provide at least one column-value pair",
		})
	}

	// Check for nil values
	for col, val := range data {
		if val == nil {
			warnings = append(warnings, Warning{
				Level:      WarnInfo,
				Message:    "Column \"" + col + "\" has nil value",
				Suggestion: "Ensure nil is intentional. Consider using sql.NullString etc.",
			})
		}
	}

	return warnings
}
