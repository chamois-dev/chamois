package app

import (
	"fmt"
	"net/http"

	"github.com/chamois-dev/chamois/internal/config"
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
