package dashboard

import (
	"log/slog"
	"net/http"

	"github.com/chamois-dev/chamois/internal/middleware"
	"github.com/chamois-dev/chamois/internal/web"
)

type Handler struct {
	renderer       *web.Renderer
	authMiddleware *middleware.Auth
}

func NewHandler(deps Deps) *Handler {
	return &Handler{
		renderer:       deps.Renderer,
		authMiddleware: deps.AuthMiddleware,
	}
}

// Dashboard servers dashboard page.
func (h *Handler) Dashboard(w http.ResponseWriter, r *http.Request) {
	if err := h.renderer.RenderPage(w, r, "dashboard", nil); err != nil {
		slog.Error("failed to render dashboard page", "err", err)
		h.renderer.RenderErrorPartial(w, http.StatusInternalServerError, "Internal server error")
	}
}
