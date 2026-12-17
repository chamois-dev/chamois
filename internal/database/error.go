package database

import (
	"database/sql"
	"errors"

	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

var (
	ErrNoRecord         = errors.New("no record found")
	ErrUniqueConstraint = errors.New("unique constraint")
)

// WrapDBError maps database errors to `database.Err*`.
func WrapDBError(err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, sql.ErrNoRows) {
		return ErrNoRecord
	}

	liteErr, ok := err.(*sqlite.Error)
	if !ok {
		return err
	}

	code := liteErr.Code()
	switch code {
	case sqlite3.SQLITE_CONSTRAINT_UNIQUE:
		return ErrUniqueConstraint
	}

	return err
}
