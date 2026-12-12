package survey

// CreateRequest is the request body of creating a survey.
type CreateRequest struct {
	Rating string `json:"rating"`
}

// IndexView stores names of survey options for index page.
type IndexView struct {
	Names []string
}

// SubmitResultView stores needed parameters
// to render HTML after survey submission.
type SubmitResultView struct {
	IsSuccessful bool
}
