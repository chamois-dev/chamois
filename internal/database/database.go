package database

import (
	"database/sql"
	"fmt"
	"log/slog"
	"path"

	"github.com/chamois-dev/chamois/internal/config"
	"github.com/chamois-dev/chamois/internal/repository"
)

// New creates and connects a SQLite database,
// then runs migration.
func New(cfg *config.Config) (*sql.DB, *repository.Queries, error) {
	dsn := path.Join(cfg.DataDir, cfg.DBName)
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, nil, fmt.Errorf("open database: %w", err)
	}

	q := repository.New(db)

	slog.Info("database connected", "dsn", dsn)

	// Run database initialization and migration.
	if err := migrate(db, q); err != nil {
		return nil, nil, fmt.Errorf("migrate database: %w", err)
	}

	return db, q, nil
}
