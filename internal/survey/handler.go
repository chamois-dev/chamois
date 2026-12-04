package survey

import (
	"errors"
	"log/slog"
	"net/http"

	"github.com/chamois-dev/chamois/internal/api"
)

type Handler struct {
	svc *Service
}

func NewHandler(deps Deps) *Handler {
	return &Handler{
		svc: NewService(deps),
	}
}

// Create godoc
//
//	@Summary		Create a survey record
//	@Description	Receive anonymous survey from respondents.
//	@Tags			survey
//	@Accept			json
//	@Produce		json
//	@Param			request	body	CreateRequest	true	"survey payload"
//	@Success		201
//	@Failure		400	{object}	api.ErrorResponse	"invalid payload"
//	@Failure		500	{object}	api.ErrorResponse	"internel server error"
//	@Router			/api/surveys [POST]
func (h *Handler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateRequest

	err := api.DecodeJSON(r.Body, &req)
	if err != nil {
		api.ResponseJSON(
			w,
			http.StatusBadRequest,
			api.ErrorResponse{Err: api.InvalidPayloadMsg},
		)
		return
	}

	err = h.svc.Create(r.Context(), &req)
	if err != nil {
		switch {
		case errors.Is(err, ErrInvalidRating):
			api.ResponseJSON(
				w,
				http.StatusBadRequest,
				api.ErrorResponse{Err: api.InvalidPayloadMsg},
			)
		default:
			api.ResponseJSON(
				w,
				http.StatusInternalServerError,
				api.ErrorResponse{Err: api.InternelServerErrorMsg},
			)
		}

		slog.Error("failed to create survey", "rating", req.Rating, "err", err)
		return
	}

	slog.Debug("survey record created", "rating", req.Rating)
	w.WriteHeader(http.StatusCreated)
}
