package api

import (
	"encoding/json"
	"io"
)

// DecodeJSON is a helper to bind a JSON body
// to a struct, while disallowing unknown fields.
func DecodeJSON(r io.Reader, v any) error {
	decoder := json.NewDecoder(r)
	decoder.DisallowUnknownFields()
	return decoder.Decode(v)
}
