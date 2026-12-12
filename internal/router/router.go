package router

import (
	"fmt"
	"net/http"

	"github.com/chamois-dev/chamois/internal/survey"
	"github.com/chamois-dev/chamois/internal/web"
)

type Deps struct {
	Survey survey.Deps
}

// RegisterRoutes registers all HTTP endpoints.
func RegisterRoutes(mux *http.ServeMux, deps Deps) error {
	survey.NewHandler(deps.Survey).RegisterRoutes(mux)

	if err := web.HandleStatic(mux); err != nil {
		return fmt.Errorf("register static route: %w", err)
	}

	return nil
}
