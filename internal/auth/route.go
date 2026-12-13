package auth

import (
	"net/http"

	"github.com/chamois-dev/chamois/internal/middleware"
)

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /login", h.Login)
	mux.Handle("GET /login", middleware.Chain(
		http.HandlerFunc(h.LoginPage),
		h.authMiddleware.OptionalAuth,
	))

	mux.HandleFunc("POST /register", h.Register)
	mux.Handle("GET /register", middleware.Chain(
		http.HandlerFunc(h.RegisterPage),
		h.authMiddleware.OptionalAuth,
	))

	mux.Handle("POST /logout", middleware.Chain(
		http.HandlerFunc(h.Logout),
		h.authMiddleware.Auth,
	))
}
