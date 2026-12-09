package survey

// CreateRequest is the request body of creating a survey.
type CreateRequest struct {
	Rating string `json:"rating"`
}

// SubmitResultView stores needed parameters
// to render HTML after survey submission.
type SubmitResultView struct {
	IsSuccessful bool
}
