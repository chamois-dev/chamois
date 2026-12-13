package session

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"time"

	"github.com/chamois-dev/chamois/internal/config"
	"github.com/chamois-dev/chamois/internal/database"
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

// Get returns a session. If the session does not exist, or the session is expired,
// `ErrSessionNotFound` is returned.
func (s *Service) Get(ctx context.Context, sessionID string) (*model.Session, error) {
	session, err := s.q.GetSessionByID(ctx, sessionID)
	if err != nil {
		if errors.Is(database.WrapDBError(err), database.ErrNoRecord) {
			return nil, ErrSessionNotFound
		}

		return nil, fmt.Errorf("query session: %w", err)
	}

	// Check if the session is expired.
	if !time.Now().Before(session.ExpiresAt) {
		if err := s.Delete(ctx, sessionID); err != nil {
			return nil, err
		}
		return nil, ErrSessionNotFound
	}

	return &session, nil
}

// Delete deletes a session.
func (s *Service) Delete(ctx context.Context, sessionID string) error {
	err := s.q.DeleteSessionByID(ctx, sessionID)
	if err != nil {
		return fmt.Errorf("delete session %v: %w", sessionID, err)
	}
	return nil
}

// generateID generates a session ID with length 32.
func generateID() (string, error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", err
	}

	return base64.RawURLEncoding.EncodeToString(b), nil
}
