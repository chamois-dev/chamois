package survey

import "errors"

var (
	// ErrInvalidRating distinguishes that a rating is invalid.
	ErrInvalidRating = errors.New("invalid rating")
	// ErrSurveyNotFound is returned when survey query is not found.
	ErrSurveyNotFound = errors.New("survey not found")
)
