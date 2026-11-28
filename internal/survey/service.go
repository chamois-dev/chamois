package survey

import (
	"context"
	"fmt"

	"github.com/chamois-dev/chamois/internal/repository"
	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

type Deps struct {
	Q *repository.Queries
}

type Service struct {
	q *repository.Queries
}

func NewService(deps Deps) *Service {
	return &Service{
		q: deps.Q,
	}
}

// Create inserts a survey record. If the rating is invalid,
// it returns `ErrInvalidRating`.
func (s *Service) Create(ctx context.Context, req *CreateRequest) error {
	if err := s.q.CreateSurvey(ctx, req.Rating); err != nil {
		// Validate the rating.
		if liteErr, ok := err.(*sqlite.Error); ok &&
			liteErr.Code() == sqlite3.SQLITE_CONSTRAINT_CHECK {
			return fmt.Errorf("%w: %s", ErrInvalidRating, req.Rating)
		}

		return fmt.Errorf("create survey: %w", err)
	}
	return nil
}
