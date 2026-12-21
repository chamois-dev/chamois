package database

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"path"

	"github.com/chamois-dev/chamois/internal/asset"
	"github.com/chamois-dev/chamois/internal/repository"
)

// migrate initializes the database at first,
// then runs migration scripts.
func migrate(db *sql.DB, q *repository.Queries) error {
	ctx := context.Background()

	// Initialize the database.
	if err := initDB(ctx, db, q); err != nil {
		return fmt.Errorf("initialize database: %w", err)
	}

	// Open SQL path.
	sqlFS, err := asset.MigrationFS.ReadDir(asset.MigrationPath)
	if err != nil {
		return fmt.Errorf("open migration directory: %w", err)
	}

	// Query completed migrations.
	completedNames, err := q.GetCompletedMigrations(ctx)
	if err != nil {
		return fmt.Errorf("query completed migratons: %w", err)
	}

	completed := make(map[string]struct{})
	for _, name := range completedNames {
		completed[name] = struct{}{}
	}

	// Run migration scripts.
	for _, entry := range sqlFS {
		name := entry.Name()
		if _, ok := completed[name]; ok {
			continue
		}

		slog.Debug("run database migration", "name", name)

		content, err := sqlFileContent(name)
		if err != nil {
			return fmt.Errorf("open sql file %s: %w", name, err)
		}

		if err := execSQLFile(db, content); err != nil {
			return fmt.Errorf("execute sql file %s: %w", name, err)
		}

		if err := q.CreateMigration(ctx, name); err != nil {
			return fmt.Errorf("create migration record for %s: %w", name, err)
		}
	}

	slog.Info("run database migration successfully")

	return nil
}

// initDB initializes the database by executing `asset.InitSQL`.
func initDB(ctx context.Context, db *sql.DB, q *repository.Queries) error {
	// Initialize database.
	content, err := sqlFileContent(asset.InitSQL)
	if err != nil {
		return fmt.Errorf("open initialization sql: %w", err)
	}

	if err := execSQLFile(db, content); err != nil {
		return fmt.Errorf("run initialization sql: %w", err)
	}

	// Mark as completed.
	if err := q.CreateMigration(ctx, asset.InitSQL); err != nil {
		return fmt.Errorf("create migartion record: %w", err)
	}

	slog.Info("database initialized")
	return nil
}

// execSQLFile executes a SQL file inside an transaction,
// and rollback if failed.
func execSQLFile(db *sql.DB, content string) error {
	// Create transaction.
	tx, err := db.Begin()
	if err != nil {
		return fmt.Errorf("create transaction: %w", err)
	}

	// Execute SQL.
	// Rollback if failed.
	_, err = tx.Exec(content)
	if err != nil {
		if txErr := tx.Rollback(); txErr != nil {
			return fmt.Errorf("transaction rollback: %w", txErr)
		}
		return fmt.Errorf("execute sql: %w", err)
	}

	// Commit the transaction.
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}

	return nil
}

// sqlFileContent reads the SQL file content from `asset.MigrationFS`.
func sqlFileContent(name string) (string, error) {
	sqlPath := path.Join(asset.MigrationPath, name)
	content, err := asset.MigrationFS.ReadFile(sqlPath)
	if err != nil {
		return "", err
	}
	return string(content), nil
}
