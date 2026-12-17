package dashboard

import (
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/chamois-dev/chamois/internal/middleware"
	"github.com/chamois-dev/chamois/internal/web"
)

type Handler struct {
	renderer       *web.Renderer
	authMiddleware *middleware.Auth
	svc            *Service
}

func NewHandler(deps Deps) *Handler {
	return &Handler{
		renderer:       deps.Renderer,
		authMiddleware: deps.AuthMiddleware,
		svc:            NewService(deps),
	}
}

// Dashboard servers dashboard page.
func (h *Handler) Dashboard(w http.ResponseWriter, r *http.Request) {
	if err := h.renderer.RenderPage(w, r, "dashboard", nil); err != nil {
		slog.Error("failed to render dashboard page", "err", err)
		h.renderer.RenderErrorPartial(w, http.StatusInternalServerError, "Internal server error")
	}
}

// Generate handles daily report generation request.
func (h *Handler) Generate(w http.ResponseWriter, r *http.Request) {
	date := r.URL.Query().Get("date")
	from, err := time.Parse("2006-01-02", date)
	slog.Debug("receive generate report request", "date", date, "from", from)
	if err != nil {
		slog.Error("failed to parse from time", "from", from, "err", err)
		h.renderer.RenderErrorPartial(w, http.StatusBadRequest, "Invalid date")
		return
	}

	to := from.AddDate(0, 0, 1)
	filePath, err := h.svc.Generate(r.Context(), from, to)
	if err != nil {
		slog.Error("failed to generate report", "err", err)
		h.renderer.RenderErrorPartial(w, http.StatusInternalServerError, "Internal server error")
		return
	}

	file, err := os.Open(filePath)
	if err != nil {
		slog.Error("failed to open file", "path", filePath, "err", err)
		h.renderer.RenderErrorPartial(w, http.StatusInternalServerError, "Internal server error")
		return
	}

	w.Header().Set("Content-Type", "text/csv")
	w.Header().Set(
		"Content-Disposition",
		fmt.Sprintf("attachment; filename=%q", filepath.Base(file.Name())),
	)

	_, err = io.Copy(w, file)
	if err != nil {
		slog.Error("failed to copy file to download", "err", err)
	}
}
