package htmx

import (
	"net/http"
)

// Redirect handles redirection in HTMX's way.
func Redirect(w http.ResponseWriter, u string, status int) {
	w.Header().Set("HX-Redirect", u)
	w.WriteHeader(status)
}
