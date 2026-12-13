package middleware

import (
	"context"
	"log/slog"
	"net/http"

	"github.com/chamois-dev/chamois/internal/htmx"
	"github.com/chamois-dev/chamois/internal/session"
)

// AuthInfo holds authentication information.
type AuthInfo struct {
	UserID        int64
	SessionID     string
	Authenticated bool
}

// authInfoKey is the context key of `AuthInfo`.
type authInfoKey struct{}

type AuthMiddleware struct {
	sessionSvc *session.Service
}

func NewAuthMiddleware(sessionSvc *session.Service) *AuthMiddleware {
	return &AuthMiddleware{sessionSvc: sessionSvc}
}

// Auth looks up a session at first. If the session is invalid, it redirects to `/login`.
// If the session is valid, it constructs `AuthInfo` and adds it to context.
func (m *AuthMiddleware) Auth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Lookup the session at first.
		sessionCookie, err := r.Cookie("session_id")
		if err != nil {
			htmx.Redirect(w, "/login", http.StatusSeeOther)
			return
		}

		sessionID := sessionCookie.Value
		s, err := m.sessionSvc.Get(r.Context(), sessionID)
		if err != nil {
			htmx.Redirect(w, "/login", http.StatusSeeOther)
			return
		}

		info := AuthInfo{
			UserID:        s.UserID,
			SessionID:     sessionID,
			Authenticated: true,
		}

		// Add authentication information to context.
		ctx := context.WithValue(r.Context(), authInfoKey{}, info)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// OptionalAuth adds user information to context for frontend rendering.
func (m *AuthMiddleware) OptionalAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		info := AuthInfo{Authenticated: false}

		// Lookup the session at first.
		sessionCookie, err := r.Cookie("session_id")
		if err != nil {
			ctx := context.WithValue(r.Context(), authInfoKey{}, info)
			next.ServeHTTP(w, r.WithContext(ctx))
			return
		}

		sessionID := sessionCookie.Value
		s, err := m.sessionSvc.Get(r.Context(), sessionID)
		if err != nil {
			ctx := context.WithValue(r.Context(), authInfoKey{}, info)
			next.ServeHTTP(w, r.WithContext(ctx))
			return
		}

		info = AuthInfo{
			UserID:        s.UserID,
			SessionID:     sessionID,
			Authenticated: true,
		}

		// Add authentication information to context.
		ctx := context.WithValue(r.Context(), authInfoKey{}, info)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

// CtxAuthInfo extracts `AuthInfo` from context.
func CtxAuthInfo(ctx context.Context) (AuthInfo, bool) {
	info, ok := ctx.Value(authInfoKey{}).(AuthInfo)
	if !ok {
		slog.Error("failed to extract auth info from context", "value", ctx.Value(authInfoKey{}))
	}
	return info, ok
}
