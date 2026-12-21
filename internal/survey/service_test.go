package survey_test

import (
	"context"
	"errors"
	"testing"

	"github.com/chamois-dev/chamois/internal/config"
	"github.com/chamois-dev/chamois/internal/database"
	"github.com/chamois-dev/chamois/internal/repository"
	"github.com/chamois-dev/chamois/internal/survey"
	_ "modernc.org/sqlite"
)

func newTestDB() (*repository.Queries, error) {
	cfg := &config.Config{
		DBName:  "",
		DataDir: "",
	}

	_, q, err := database.New(cfg)
	return q, err
}

func TestService_Create(t *testing.T) {
	q, err := newTestDB()
	if err != nil {
		t.Errorf("create test database: %v", err)
	}

	validRatings := []string{"Good", "OK", "Poor"}
	invalidRatings := []string{"good", "bad", "ok", "poor", "", " "}

	tests := []struct {
		name string // description of this test case
		// Named input parameters for receiver constructor.
		deps survey.Deps
		// Named input parameters for target function.
		req *survey.CreateRequest
		err error
	}{}

	for _, rating := range validRatings {
		tests = append(tests, struct {
			name string
			deps survey.Deps
			req  *survey.CreateRequest
			err  error
		}{
			name: "valid rating",
			deps: survey.Deps{Q: q},
			req:  &survey.CreateRequest{Rating: rating},
			err:  nil,
		})
	}

	for _, rating := range invalidRatings {
		tests = append(tests, struct {
			name string
			deps survey.Deps
			req  *survey.CreateRequest
			err  error
		}{
			name: "invalid rating",
			deps: survey.Deps{Q: q},
			req:  &survey.CreateRequest{Rating: rating},
			err:  survey.ErrInvalidRating,
		})
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := survey.NewService(tt.deps)
			gotErr := s.Create(context.Background(), tt.req)
			if gotErr != nil {
				if tt.err == nil {
					t.Errorf("Create() failed: %v", gotErr)
				}

				if !errors.Is(gotErr, tt.err) {
					t.Errorf("Expect error: %v, got: %v", tt.err, gotErr)
				}

				return
			}
		})
	}
}
