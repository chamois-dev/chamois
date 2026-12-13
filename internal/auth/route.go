package auth

import "net/http"

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("POST /login", h.Login)
	mux.HandleFunc("GET /login", h.LoginPage)

	mux.HandleFunc("POST /register", h.Register)
	mux.HandleFunc("GET /register", h.RegisterPage)

	mux.Handle("POST /logout", h.authMiddleware.Auth(http.HandlerFunc(h.Logout)))
}
