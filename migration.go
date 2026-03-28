package goqb

import (
	"context"
	"fmt"
	"time"
)

// Migration represents a single database migration with up and down SQL.
type Migration struct {
	// ID is a unique identifier for the migration (e.g., "001_create_users").
	ID string
	// Up is the SQL to apply the migration.
	Up string
	// Down is the SQL to roll back the migration.
	Down string
}

// Migrate applies all pending migrations in order.
// It creates the goqb_migrations tracking table if it doesn't exist.
func (d *DB) Migrate(migrations []Migration) error {
	return d.MigrateCtx(context.Background(), migrations)
}

// MigrateCtx applies all pending migrations with context.
func (d *DB) MigrateCtx(ctx context.Context, migrations []Migration) error {
	// Create migrations table
	createSQL := `CREATE TABLE IF NOT EXISTS goqb_migrations (
		id TEXT PRIMARY KEY,
		applied_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
	)`
	if _, err := d.db.ExecContext(ctx, createSQL); err != nil {
		return fmt.Errorf("goqb: create migrations table: %w", err)
	}

	for _, m := range migrations {
		// Check if already applied
		var count int
		checkQuery := ReplacePlaceholders("SELECT COUNT(*) FROM goqb_migrations WHERE id = ?", d.dialect)
		err := d.db.QueryRowContext(ctx, checkQuery, m.ID).Scan(&count)
		if err != nil {
			return fmt.Errorf("goqb: check migration %s: %w", m.ID, err)
		}
		if count > 0 {
			continue // Already applied
		}

		// Apply migration in transaction
		tx, err := d.db.BeginTx(ctx, nil)
		if err != nil {
			return fmt.Errorf("goqb: begin migration %s: %w", m.ID, err)
		}

		if _, err := tx.ExecContext(ctx, m.Up); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("goqb: migration %s up: %w", m.ID, err)
		}

		insertMigQuery := ReplacePlaceholders("INSERT INTO goqb_migrations (id, applied_at) VALUES (?, ?)", d.dialect)
		if _, err := tx.ExecContext(ctx, insertMigQuery, m.ID, time.Now()); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("goqb: record migration %s: %w", m.ID, err)
		}

		if err := tx.Commit(); err != nil {
			return fmt.Errorf("goqb: commit migration %s: %w", m.ID, err)
		}

		if d.logLevel >= LogInfo {
			d.logger.Info("goqb: applied migration: %s", m.ID)
		}
	}

	return nil
}

// Rollback rolls back the last n applied migrations.
func (d *DB) Rollback(migrations []Migration, n int) error {
	return d.RollbackCtx(context.Background(), migrations, n)
}

// RollbackCtx rolls back migrations with context.
func (d *DB) RollbackCtx(ctx context.Context, migrations []Migration, n int) error {
	// Get applied migrations in reverse order
	listQuery := ReplacePlaceholders("SELECT id FROM goqb_migrations ORDER BY applied_at DESC LIMIT ?", d.dialect)
	rows, err := d.db.QueryContext(ctx, listQuery, n)
	if err != nil {
		return fmt.Errorf("goqb: query migrations: %w", err)
	}
	defer rows.Close()

	var applied []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return fmt.Errorf("goqb: scan migration: %w", err)
		}
		applied = append(applied, id)
	}
	if err := rows.Err(); err != nil {
		return err
	}

	// Build migration ID → Down SQL map
	downMap := make(map[string]string, len(migrations))
	for _, m := range migrations {
		downMap[m.ID] = m.Down
	}

	for _, id := range applied {
		downSQL, ok := downMap[id]
		if !ok || downSQL == "" {
			return fmt.Errorf("goqb: no down migration for %s", id)
		}

		tx, err := d.db.BeginTx(ctx, nil)
		if err != nil {
			return fmt.Errorf("goqb: begin rollback %s: %w", id, err)
		}

		if _, err := tx.ExecContext(ctx, downSQL); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("goqb: migration %s down: %w", id, err)
		}

		deleteQuery := ReplacePlaceholders("DELETE FROM goqb_migrations WHERE id = ?", d.dialect)
		if _, err := tx.ExecContext(ctx, deleteQuery, id); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("goqb: remove migration %s: %w", id, err)
		}

		if err := tx.Commit(); err != nil {
			return fmt.Errorf("goqb: commit rollback %s: %w", id, err)
		}

		if d.logLevel >= LogInfo {
			d.logger.Info("goqb: rolled back migration: %s", id)
		}
	}

	return nil
}

// GetAppliedMigrations returns the list of applied migration IDs.
func (d *DB) GetAppliedMigrations() ([]string, error) {
	return d.GetAppliedMigrationsCtx(context.Background())
}

// GetAppliedMigrationsCtx returns applied migration IDs with context.
func (d *DB) GetAppliedMigrationsCtx(ctx context.Context) ([]string, error) {
	// Check if table exists first
	if !d.HasTableCtx(ctx, "goqb_migrations") {
		return nil, nil
	}

	rows, err := d.db.QueryContext(ctx, "SELECT id FROM goqb_migrations ORDER BY applied_at")
	if err != nil {
		return nil, fmt.Errorf("goqb: query migrations: %w", err)
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}
