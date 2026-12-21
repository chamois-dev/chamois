package session

import "errors"

// ErrSessionNotFound means the session is not found in the database.
var ErrSessionNotFound = errors.New("session is not found")
