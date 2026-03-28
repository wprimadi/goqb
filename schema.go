package goqb

import (
	"context"
	"database/sql"
	"fmt"
)

// ColumnInfo holds metadata about a database column.
type ColumnInfo struct {
	Name     string `json:"name"`
	Type     string `json:"type"`
	Nullable bool   `json:"nullable"`
}

// HasTable checks whether the given table exists in the database.
// This is dialect-aware: uses information_schema for MySQL/Postgres, sqlite_master for SQLite.
func (d *DB) HasTable(name string) bool {
	return d.HasTableCtx(context.Background(), name)
}

// HasTableCtx checks whether the given table exists with context.
func (d *DB) HasTableCtx(ctx context.Context, name string) bool {
	var query string
	switch d.dialect.Name() {
	case "sqlite":
		query = "SELECT COUNT(*) FROM sqlite_master WHERE type='table' AND name=?"
	case "postgres":
		query = "SELECT COUNT(*) FROM information_schema.tables WHERE table_name=?"
	default: // mysql
		query = "SELECT COUNT(*) FROM information_schema.tables WHERE table_name=?"
	}

	var count int
	err := d.db.QueryRowContext(ctx, ReplacePlaceholders(query, d.dialect), name).Scan(&count)
	return err == nil && count > 0
}

// HasColumn checks whether the given column exists in the table.
func (d *DB) HasColumn(table, column string) bool {
	return d.HasColumnCtx(context.Background(), table, column)
}

// HasColumnCtx checks whether the given column exists with context.
func (d *DB) HasColumnCtx(ctx context.Context, table, column string) bool {
	var query string
	switch d.dialect.Name() {
	case "sqlite":
		// Validate table name to prevent SQL injection in PRAGMA
		if !IsSafeIdentifier(table) {
			return false
		}
		query = fmt.Sprintf("SELECT COUNT(*) FROM pragma_table_info('%s') WHERE name=?", table)
	case "postgres":
		query = "SELECT COUNT(*) FROM information_schema.columns WHERE table_name=? AND column_name=?"
	default: // mysql
		query = "SELECT COUNT(*) FROM information_schema.columns WHERE table_name=? AND column_name=?"
	}

	var count int
	var err error
	if d.dialect.Name() == "sqlite" {
		err = d.db.QueryRowContext(ctx, query, column).Scan(&count)
	} else {
		converted := ReplacePlaceholders(query, d.dialect)
		err = d.db.QueryRowContext(ctx, converted, table, column).Scan(&count)
	}
	return err == nil && count > 0
}

// GetColumns returns column metadata for the given table.
func (d *DB) GetColumns(table string) ([]ColumnInfo, error) {
	return d.GetColumnsCtx(context.Background(), table)
}

// GetColumnsCtx returns column metadata with context.
func (d *DB) GetColumnsCtx(ctx context.Context, table string) ([]ColumnInfo, error) {
	var columns []ColumnInfo

	switch d.dialect.Name() {
	case "sqlite":
		// Validate table name to prevent SQL injection in PRAGMA
		if !IsSafeIdentifier(table) {
			return nil, fmt.Errorf("%w: %q", ErrUnsafeIdentifier, table)
		}
		rows, err := d.db.QueryContext(ctx, fmt.Sprintf("PRAGMA table_info('%s')", table))
		if err != nil {
			return nil, fmt.Errorf("goqb: get columns: %w", err)
		}
		defer rows.Close()

		for rows.Next() {
			var cid int
			var name, colType string
			var notNull int
			var dfltValue sql.NullString
			var pk int
			if err := rows.Scan(&cid, &name, &colType, &notNull, &dfltValue, &pk); err != nil {
				return nil, fmt.Errorf("goqb: scan column: %w", err)
			}
			columns = append(columns, ColumnInfo{
				Name:     name,
				Type:     colType,
				Nullable: notNull == 0,
			})
		}
		return columns, rows.Err()

	default: // mysql, postgres
		query := "SELECT column_name, data_type, is_nullable FROM information_schema.columns WHERE table_name=? ORDER BY ordinal_position"
		converted := ReplacePlaceholders(query, d.dialect)

		rows, err := d.db.QueryContext(ctx, converted, table)
		if err != nil {
			return nil, fmt.Errorf("goqb: get columns: %w", err)
		}
		defer rows.Close()

		for rows.Next() {
			var name, colType, nullable string
			if err := rows.Scan(&name, &colType, &nullable); err != nil {
				return nil, fmt.Errorf("goqb: scan column: %w", err)
			}
			columns = append(columns, ColumnInfo{
				Name:     name,
				Type:     colType,
				Nullable: nullable == "YES",
			})
		}
		return columns, rows.Err()
	}
}
