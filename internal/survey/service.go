package survey

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/chamois-dev/chamois/internal/middleware"
	"github.com/chamois-dev/chamois/internal/repository"
	"github.com/chamois-dev/chamois/internal/web"
)

type Deps struct {
	Q              *repository.Queries
	Renderer       *web.Renderer
	AuthMiddleware *middleware.AuthMiddleware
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

// Index queries all rating options to render the index page.
func (s *Service) Index(ctx context.Context) (*IndexView, error) {
	ratings, err := s.q.AllRatings(ctx)
	if err != nil {
		return nil, fmt.Errorf("query ratings: %w", err)
	}

	return &IndexView{
		Names: ratings,
	}, nil
}
