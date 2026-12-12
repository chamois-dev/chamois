package api

// Messages to be returned to the client.
const (
	InvalidPayloadMsg      = "Invalid payload"
	InternelServerErrorMsg = "Internal server error"
)

// ErrorResponse holds an error message to
// return to the client.
type ErrorResponse struct {
	Err string `json:"error"`
}
