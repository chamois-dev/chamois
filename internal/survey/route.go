package survey

import (
	"log/slog"
	"net/http"

	"github.com/chamois-dev/chamois/internal/middleware"
)

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /surveys", h.Create)
	mux.Handle("GET /survey", middleware.Chain(
		http.HandlerFunc(h.QueryByID),
		h.authMiddleware.Auth,
	))

	mux.Handle("GET /{$}", middleware.Chain(
		http.HandlerFunc(h.Index),
		h.authMiddleware.OptionalAuth,
	))

	slog.Info("survey routes registered")
}
