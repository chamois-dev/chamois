package app

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"github.com/chamois-dev/chamois/internal/config"
	"github.com/chamois-dev/chamois/internal/database"
)

type App struct {
	Cfg *config.Config
	Mux *http.ServeMux
}

func New() (*App, error) {
	// Load configuration.
	cfg, err := config.New()
	if err != nil {
		return nil, fmt.Errorf("read configuration: %w", err)
	}

	// Setup default logger.
	initLogger(cfg)

	// Create data directory.
	if err := initDataDir(cfg.DataDir); err != nil {
		return nil, err
	}

	// Open database and run migration.
	_, _, err = database.New(cfg)
	if err != nil {
		return nil, fmt.Errorf("create database: %w", err)
	}

	// Create HTTP handler.
	mux := http.NewServeMux()

	return &App{
		Cfg: cfg,
		Mux: mux,
	}, nil
}

func (a *App) Run() error {
	if err := http.ListenAndServe(":8080", a.Mux); err != nil {
		return fmt.Errorf("listen and serve: %w,", err)
	}

	return nil
}

// initDataDir creates the data directory.
func initDataDir(dir string) error {
	if err := os.MkdirAll(dir, os.ModePerm); err != nil {
		return fmt.Errorf("create data directory %s: %w", dir, err)
	}
	slog.Info("data directory created", "path", dir)
	return nil
}
