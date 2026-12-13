package auth

import (
	"errors"
	"log/slog"
	"net/http"
	"time"

	"github.com/chamois-dev/chamois/internal/htmx"
	"github.com/chamois-dev/chamois/internal/session"
	"github.com/chamois-dev/chamois/internal/web"
)

type Handler struct {
	svc        *Service
	sessionSvc *session.Service
	renderer   *web.Renderer
}

func NewHandler(deps Deps) *Handler {
	return &Handler{
		svc:        NewService(deps),
		sessionSvc: deps.SessionSvc,
		renderer:   deps.Renderer,
	}
}

// Login handles login requests.
func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	username, password, err := parseUserPasswordForm(r)
	if err != nil {
		h.renderer.RenderErrorPartial(w, http.StatusBadRequest, "Bad request")
		return
	}

	slog.Debug("receive login request", "username", username)

	userID, err := h.svc.Authenticate(r.Context(), username, password)
	if err != nil {
		switch {
		case errors.Is(err, ErrForbidden):
			h.renderer.RenderErrorPartial(w, http.StatusForbidden, "Forbidden")
		default:
			h.renderer.RenderErrorPartial(w, http.StatusInternalServerError, "Internal server error")
			slog.Error("failed to login", "username", username, "err", err)
		}
		return
	}

	session, err := h.sessionSvc.Create(r.Context(), userID)
	if err != nil {
		h.renderer.RenderErrorPartial(w, http.StatusInternalServerError, "Internal server error")
		slog.Error(
			"failed to create session",
			"userID", userID,
			"username", username,
			"err", err,
		)
		return
	}

	// Set session cookie.
	http.SetCookie(w, &http.Cookie{
		Name:     "session_id",
		Value:    session.ID,
		HttpOnly: true,
		Path:     "/",
		MaxAge:   int(time.Until(session.ExpiresAt).Seconds()),
	})
	htmx.Redirect(w, "/", http.StatusSeeOther)
	slog.Info("user login successfully", "username", username)
}

// LoginPage serves the login page.
func (h *Handler) LoginPage(w http.ResponseWriter, r *http.Request) {
	if err := h.renderer.RenderPage(w, "login", nil); err != nil {
		slog.Error("failed to render login page", "err", err)
		h.renderer.RenderErrorPartial(w, http.StatusInternalServerError, "Internal server error")
		return
	}
}

// Register handles user registration request.
func (h *Handler) Register(w http.ResponseWriter, r *http.Request) {
	username, password, err := parseUserPasswordForm(r)
	if err != nil {
		h.renderer.RenderErrorPartial(w, http.StatusBadRequest, "Bad request")
		return
	}

	slog.Debug("receive register request", "username", username)

	if err := h.svc.Register(
		r.Context(),
		username,
		password,
	); err != nil {
		switch {
		case errors.Is(err, ErrUserExists):
			h.renderer.RenderErrorPartial(w, http.StatusConflict, "User exists")
		default:
			h.renderer.RenderErrorPartial(w, http.StatusInternalServerError, "Internal server error")
		}
		slog.Error("failed to register user", "username", username, "err", err)
		return
	}

	htmx.Redirect(w, "/login", http.StatusSeeOther)
	slog.Info("user registerd", "username", username)
}

// RegisterPage serves the register page.
func (h *Handler) RegisterPage(w http.ResponseWriter, r *http.Request) {
	if err := h.renderer.RenderPage(w, "register", nil); err != nil {
		slog.Error("failed to render login page", "err", err)
		h.renderer.RenderErrorPartial(w, http.StatusInternalServerError, "Internal server error")
		return
	}
}

// parseUserPasswordForm is a helper to parse username and password from request form.
// It returns error when receiving a malformed form.
func parseUserPasswordForm(r *http.Request) (username, password string, err error) {
	if err = r.ParseForm(); err != nil {
		return "", "", err
	}
	username = r.PostFormValue("username")
	password = r.PostFormValue("password")

	return username, password, nil
}
