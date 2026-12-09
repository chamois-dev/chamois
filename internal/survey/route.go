package survey

import (
	"log/slog"
	"net/http"
)

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /surveys", h.Create)

	slog.Info("survey routes registered")
}
