package session

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"fmt"
	"time"

	"github.com/chamois-dev/chamois/internal/config"
	"github.com/chamois-dev/chamois/internal/model"
	"github.com/chamois-dev/chamois/internal/repository"
)

type Deps struct {
	Q   *repository.Queries
	Cfg *config.Config
}

type Service struct {
	q        *repository.Queries
	lifetime time.Duration
}

func NewService(deps Deps) *Service {
	duration := time.Duration(deps.Cfg.SessionLifetime)

	return &Service{
		q:        deps.Q,
		lifetime: duration * time.Minute,
	}
}

// Create creates a session for a user.
func (s *Service) Create(ctx context.Context, userID int64) (*model.Session, error) {
	id, err := generateID()
	if err != nil {
		return nil, fmt.Errorf("generate session ID: %w", err)
	}

	session, err := s.q.CreateSession(ctx, &repository.CreateSessionParams{
		ID:        id,
		UserID:    userID,
		ExpiresAt: time.Now().Add(s.lifetime),
	})
	if err != nil {
		return nil, fmt.Errorf("create session: %w", err)
	}

	return &session, nil
}

// generateID generates a session ID with length 32.
func generateID() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(b), nil
}
