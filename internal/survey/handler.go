package survey

import (
	"errors"
	"log/slog"
	"net/http"
	"strconv"

	"github.com/chamois-dev/chamois/internal/middleware"
	"github.com/chamois-dev/chamois/internal/web"
)

type Handler struct {
	svc            *Service
	renderer       *web.Renderer
	authMiddleware *middleware.Auth
}

func NewHandler(deps Deps) *Handler {
	return &Handler{
		svc:            NewService(deps),
		renderer:       deps.Renderer,
		authMiddleware: deps.AuthMiddleware,
	}
}

// Create receives a form request, and responses an HTML partial
// for HTMX to update.
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	const partialNameDefine = "survey-submit-result"
	view := SubmitResultView{IsSuccessful: false}

	rendererLogger := slog.With(
		"name", partialNameDefine,
		"define", partialNameDefine,
		"data", view,
	)

	if err := r.ParseForm(); err != nil {
		w.WriteHeader(http.StatusBadRequest)

		if err := h.renderer.RenderPartial(
			w,
			partialNameDefine,
			partialNameDefine,
			view,
		); err != nil {
			rendererLogger.Error("failed to render partial", "err", err)
		}
		return
	}

	req := CreateRequest{
		Rating: r.PostFormValue("rating"),
	}

	err := h.svc.Create(r.Context(), &req)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidRating):
			w.WriteHeader(http.StatusBadRequest)
		default:
			w.WriteHeader(http.StatusInternalServerError)
		}

		if err := h.renderer.RenderPartial(
			w,
			partialNameDefine,
			partialNameDefine,
			view,
		); err != nil {
			rendererLogger.Error("failed to render partial", "err", err)
		}

		slog.Error("failed to create survey", "rating", req.Rating, "err", err)
		return
	}

	slog.Debug("survey record created", "rating", req.Rating)

	view.IsSuccessful = true
	w.WriteHeader(http.StatusCreated)
	if err := h.renderer.RenderPartial(
		w,
		partialNameDefine,
		partialNameDefine,
		view,
	); err != nil {
		rendererLogger.Error("failed to render partial", "err", err)
	}
}

// Index serves the index page.
func (h *Handler) Index(w http.ResponseWriter, r *http.Request) {
	data, err := h.svc.Index(r.Context())
	if err != nil {
		slog.Error("failed to get index data", "err", err)
		h.renderer.RenderErrorPartial(
			w,
			http.StatusInternalServerError,
			"Internal server error",
		)
		return
	}

	if err := h.renderer.RenderPage(w, r, "index", data); err != nil {
		slog.Error(
			"failed to render index page",
			"data", data,
			"err", err,
		)
		h.renderer.RenderErrorPartial(
			w,
			http.StatusInternalServerError,
			"Internal server error",
		)
		return
	}
}

// QueryByID handles survey query requests.
func (h *Handler) QueryByID(w http.ResponseWriter, r *http.Request) {
	// Extract ID from the GET query.
	idStr := r.URL.Query().Get("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		slog.Error("failed to convert survey ID", "id", idStr, "err", err)
		h.renderer.RenderErrorPartial(w, http.StatusBadRequest, "Bad request")
		return
	}

	view := QueryResultView{
		Found: false,
	}

	renderResult := func(status int) {
		w.WriteHeader(status)
		if err := h.renderer.RenderPartial(
			w,
			"survey-query-result",
			"survey-query-result",
			view,
		); err != nil {
			slog.Error("failed to render survey query result", "err", err)
		}
	}

	survey, err := h.svc.QueryByID(r.Context(), int64(id))
	if err != nil {
		switch {
		case errors.Is(err, ErrSurveyNotFound):
			renderResult(http.StatusNotFound)
		default:
			h.renderer.RenderErrorPartial(w, http.StatusInternalServerError, "Internal server error")
		}

		slog.Error("failed to query survey record", "id", id, "err", err)
		return
	}

	view = QueryResultView{
		ID:        survey.ID,
		Rating:    survey.Rating,
		CreatedAt: survey.CreatedAt,
		Found:     true,
	}

	renderResult(http.StatusOK)
	slog.Debug("query survey by ID successfully", "id", survey.ID)
}
