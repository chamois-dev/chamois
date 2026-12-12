package survey

// CreateRequest is the request body of creating a survey.
type CreateRequest struct {
	Rating string `json:"rating"`
}
