package app

import (
	"fmt"
	"log/slog"
	"net/http"
	"os"

	"github.com/chamois-dev/chamois/internal/auth"
	"github.com/chamois-dev/chamois/internal/config"
	"github.com/chamois-dev/chamois/internal/dashboard"
	"github.com/chamois-dev/chamois/internal/database"
	"github.com/chamois-dev/chamois/internal/middleware"
	"github.com/chamois-dev/chamois/internal/router"
	"github.com/chamois-dev/chamois/internal/session"
	"github.com/chamois-dev/chamois/internal/survey"
	"github.com/chamois-dev/chamois/internal/web"
)

// Version can be injected through
// -ldflags "-X github.com/chamois-dev/chamois/internal/app.Version=${VERSION}"
// when running `go build`.
var Version = "dev"

type App struct {
	cfg     *config.Config
	handler http.Handler
}

func New() (*App, error) {
	// Load configuration.
	cfg, err := config.New()
	if err != nil {
		return nil, fmt.Errorf("read configuration: %w", err)
	}

	// Setup default logger.
	initLogger(cfg)

	// Display version information.
	slog.Info("start chamois server", "version", Version)

	// Create data directory.
	if err := initDataDir(cfg.DataDir); err != nil {
		return nil, err
	}

	// Open database and run migration.
	_, q, err := database.New(cfg)
	if err != nil {
		return nil, fmt.Errorf("create database: %w", err)
	}

	// Create HTTP handler.
	mux := http.NewServeMux()

	// Create web renderer.
	renderer, err := web.NewRenderer()
	if err != nil {
		return nil, fmt.Errorf("create web renderer: %w", err)
	}

	// Create session service.
	sessionSvc := session.NewService(session.Deps{Q: q, Cfg: cfg})
	authMiddleware := middleware.NewAuth(sessionSvc)

	// Register routes.
	if err := router.RegisterRoutes(
		mux,
		router.Deps{
			Survey:    survey.Deps{Q: q, Renderer: renderer, AuthMiddleware: authMiddleware},
			Auth:      auth.Deps{Q: q, Renderer: renderer, SessionSvc: sessionSvc, AuthMiddleware: authMiddleware},
			Dashboard: dashboard.Deps{Renderer: renderer, AuthMiddleware: authMiddleware, Q: q, Cfg: cfg},
		},
	); err != nil {
		return nil, fmt.Errorf("register routes: %w", err)
	}

	// Register common middlewares.
	handler := middleware.Logging(mux)

	return &App{
		cfg:     cfg,
		handler: handler,
	}, nil
}

func (a *App) Run() error {
	server := &http.Server{
		Addr:    fmt.Sprintf(":%v", a.cfg.Port),
		Handler: a.handler,
	}

	slog.Info("starting the http server", "addr", server.Addr)
	if err := server.ListenAndServe(); err != nil {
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
