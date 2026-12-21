package auth

import "errors"

var (
	// ErrForbidden means the authentication fails.
	ErrForbidden = errors.New("forbidden")
	// ErrUserExists means the user exists when registering a new one.
	ErrUserExists = errors.New("user exists")
)
