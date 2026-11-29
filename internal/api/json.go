package api

import (
	"encoding/json"
	"io"
	"net/http"
)

// DecodeJSON is a helper to bind a JSON body
// to a struct, while disallowing unknown fields.
func DecodeJSON(r io.Reader, v any) error {
	decoder := json.NewDecoder(r)
	decoder.DisallowUnknownFields()
	return decoder.Decode(v)
}

// ResponseJSON sends a JSON response to the client.
func ResponseJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v)
}
