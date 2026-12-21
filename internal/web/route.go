package web

import (
	"net/http"
)

// HandleStatic serves static resources in `staticFS`.
func HandleStatic(mux *http.ServeMux) error {
	fileServer := http.FileServerFS(staticFS)
	mux.Handle("GET /static/", fileServer)

	return nil
}
