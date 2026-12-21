package dashboard

import (
	"log/slog"
	"net/http"

	"github.com/chamois-dev/chamois/internal/middleware"
)

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.Handle("GET /dashboard", middleware.Chain(
		http.HandlerFunc(h.Dashboard),
		h.authMiddleware.Auth,
	))

	mux.Handle(
		"GET /dashboard/report",
		middleware.Chain(
			http.HandlerFunc(h.Generate),
			h.authMiddleware.Auth,
		),
	)

	slog.Info("dashboard routes registered")
}
