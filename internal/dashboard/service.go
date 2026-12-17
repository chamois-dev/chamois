package dashboard

import (
	"context"
	"encoding/csv"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/chamois-dev/chamois/internal/config"
	"github.com/chamois-dev/chamois/internal/middleware"
	"github.com/chamois-dev/chamois/internal/repository"
	"github.com/chamois-dev/chamois/internal/web"
)

type Deps struct {
	Q              *repository.Queries
	Cfg            *config.Config
	AuthMiddleware *middleware.Auth
	Renderer       *web.Renderer
}

type Service struct {
	q   *repository.Queries
	cfg *config.Config
}

func NewService(deps Deps) *Service {
	return &Service{
		q:   deps.Q,
		cfg: deps.Cfg,
	}
}

// Generate generates a survey report between `from` and `to`.
// It returns the path to the generated CSV file.
func (s *Service) Generate(ctx context.Context, from, to time.Time) (string, error) {
	from = startOfDay(from)
	to = startOfDay(to)

	filePath := filepath.Join(
		s.cfg.DataDir,
		from.Format("2006-01-02")+".csv",
	)

	_, err := os.Stat(filePath)
	// File exists.
	if err == nil && isBeforeToday(from) {
		slog.Debug("hit cache when generate report", "path", filePath)
		return filePath, nil
	}

	// Query surveys.
	surveys, err := s.q.GetSurveysBetween(ctx, &repository.GetSurveysBetweenParams{
		FromCreatedAt: from,
		ToCreatedAt:   to,
	})
	if err != nil {
		return "", fmt.Errorf("query daily report: %w", err)
	}

	slog.Debug("get surveys between", "from", from, "to", to, "len", len(surveys))

	// Create CSV file.
	file, err := os.Create(filePath)
	if err != nil {
		return "", fmt.Errorf("create file: %w", err)
	}
	defer file.Close() //nolint

	// Write the CSV file.
	w := csv.NewWriter(file)
	for _, survey := range surveys {
		if err := w.Write([]string{
			strconv.Itoa(int(survey.ID)),
			survey.Rating,
			survey.CreatedAt.String(),
		}); err != nil {
			return "", fmt.Errorf("write csv row: %w", err)
		}
	}

	// Commit changes.
	w.Flush()

	if err := w.Error(); err != nil {
		return "", fmt.Errorf("write csv: %w", err)
	}

	return filePath, nil
}

// isBeforeToday checks whether a date is before today.
func isBeforeToday(date time.Time) bool {
	today := time.Now()
	today = time.Date(today.Year(), today.Month(), today.Day(), 0, 0, 0, 0, today.Location())
	return date.Before(today)
}

// startOfDay converts the given time to the start of that day.
func startOfDay(t time.Time) time.Time {
	return time.Date(
		t.Year(),
		t.Month(),
		t.Day(),
		0, 0, 0, 0,
		t.Location(),
	)
}
