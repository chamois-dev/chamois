package router

import (
	"net/http"

	"github.com/chamois-dev/chamois/internal/repository"
	"github.com/chamois-dev/chamois/internal/survey"
)

type Deps struct {
	Q *repository.Queries
}

// RegisterRoutes registers all HTTP endpoints.
func RegisterRoutes(mux *http.ServeMux, deps Deps) {
	survey.NewHandler(survey.Deps{Q: deps.Q}).RegisterRoutes(mux)
}
