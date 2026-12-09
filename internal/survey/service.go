package survey

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/chamois-dev/chamois/internal/repository"
	"github.com/chamois-dev/chamois/internal/web"
)

type Deps struct {
	Q        *repository.Queries
	Renderer *web.Renderer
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
	// Validate the rating.
	exist, err := s.q.RatingExists(ctx, req.Rating)
	if err != nil {
		return fmt.Errorf("check rating existence: %w", err)
	}

	if !exist {
		return fmt.Errorf("%w: %s", ErrInvalidRating, req.Rating)
	}

	if err := s.q.CreateSurvey(ctx, req.Rating); err != nil {
		return fmt.Errorf("create survey: %w", err)
	}

	slog.Debug("survey created", "rating", req.Rating)

	return nil
}
