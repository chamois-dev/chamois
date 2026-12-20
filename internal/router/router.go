package router

import (
	"fmt"
	"net/http"

	"github.com/chamois-dev/chamois/internal/auth"
	"github.com/chamois-dev/chamois/internal/dashboard"
	"github.com/chamois-dev/chamois/internal/survey"
	"github.com/chamois-dev/chamois/internal/web"
)

type Deps struct {
	Survey    survey.Deps
	Auth      auth.Deps
	Dashboard dashboard.Deps
}

// RegisterRoutes registers all HTTP endpoints.
func RegisterRoutes(mux *http.ServeMux, deps Deps) error {
	survey.NewHandler(deps.Survey).RegisterRoutes(mux)
	auth.NewHandler(deps.Auth).RegisterRoutes(mux)
	dashboard.NewHandler(deps.Dashboard).RegisterRoutes(mux)

	if err := web.HandleStatic(mux); err != nil {
		return fmt.Errorf("register static route: %w", err)
	}

	// Handle non-exist patterns (404).
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.NotFound(w, r)
	})

	return nil
}
