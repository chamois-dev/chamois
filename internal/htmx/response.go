package htmx

import (
	"net/http"
)

// Redirect handles htmx and http redirection.
func Redirect(w http.ResponseWriter, r *http.Request, u string, status int) {
	if r.Header.Get("HX-Request") == "true" {
		w.Header().Set("HX-Redirect", u)
		w.WriteHeader(status)
		return
	}

	http.Redirect(w, r, u, status)
}
