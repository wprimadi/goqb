package goqb

import "strings"

// SubQuery wraps a Builder's SELECT output as a subquery expression.
type SubQuery struct {
	query string
	args  []interface{}
}

// NewSubQuery creates a subquery from a Builder.
// The builder's SELECT query is captured at call time.
func NewSubQuery(b *Builder) *SubQuery {
	query, args := b.buildSelect()
	return &SubQuery{query: query, args: args}
}

// WhereSubQuery adds a WHERE condition using a subquery.
// Example: WhereSubQuery("id", "IN", sub) → WHERE id IN (SELECT ...)
func (b *Builder) WhereSubQuery(column, operator string, sub *SubQuery) *Builder {
	var sb strings.Builder
	sb.WriteString(column)
	sb.WriteByte(' ')
	sb.WriteString(operator)
	sb.WriteString(" (")
	sb.WriteString(sub.query)
	sb.WriteByte(')')

	b.wheres = append(b.wheres, whereClause{
		condition: sb.String(),
		args:      sub.args,
	})
	return b
}

// FromSubQuery sets the FROM clause to a subquery with an alias.
// Example: FromSubQuery(sub, "t") → FROM (SELECT ...) AS t
// Note: subquery args are injected via a hidden WHERE clause to maintain arg ordering.
func (b *Builder) FromSubQuery(sub *SubQuery, alias string) *Builder {
	b.table = "(" + sub.query + ") AS " + alias
	if len(sub.args) > 0 {
		// Prepend a synthetic where clause that only contributes args
		// This is inserted at position 0 so args are in correct order
		synthetic := whereClause{condition: "1=1", args: sub.args}
		b.wheres = append([]whereClause{synthetic}, b.wheres...)
	}
	return b
}
