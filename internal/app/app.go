package app

import (
	"fmt"
	"net/http"
)

type App struct {
	Mux *http.ServeMux
}

func New() (*App, error) {
	mux := http.NewServeMux()

	return &App{
		Mux: mux,
	}, nil
}

func (a *App) Run() error {
	if err := http.ListenAndServe(":8080", a.Mux); err != nil {
		return fmt.Errorf("listen and serve: %w,", err)
	}

	return nil
}
