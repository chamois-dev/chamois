package auth

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/chamois-dev/chamois/internal/database"
	"github.com/chamois-dev/chamois/internal/middleware"
	"github.com/chamois-dev/chamois/internal/repository"
	"github.com/chamois-dev/chamois/internal/session"
	"github.com/chamois-dev/chamois/internal/web"
	"golang.org/x/crypto/bcrypt"
)

const dummyPassword = "$2a$10$UEqy0AAug6yVyoxPviGK5.YDppMXaawN9arpOW07tAqZkTolBmZby"

type Deps struct {
	Q              *repository.Queries
	SessionSvc     *session.Service
	Renderer       *web.Renderer
	AuthMiddleware *middleware.AuthMiddleware
}

type Service struct {
	q          *repository.Queries
	sessionSvc *session.Service
}

func NewService(deps Deps) *Service {
	return &Service{
		q:          deps.Q,
		sessionSvc: deps.SessionSvc,
	}
}

// Authenticate authenticates the username and password.
func (s *Service) Authenticate(ctx context.Context, username, password string) (int64, error) {
	user, err := s.q.GetUserByUsername(ctx, username)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			// Avoid time difference.
			_ = bcrypt.CompareHashAndPassword([]byte(dummyPassword), []byte(password))
			return 0, ErrForbidden
		}

		return 0, fmt.Errorf("query user: %w", err)
	}

	if err := bcrypt.CompareHashAndPassword(
		[]byte(user.Password),
		[]byte(password),
	); err != nil {
		return 0, ErrForbidden
	}

	return user.ID, nil
}

// Register registers a new user.
func (s *Service) Register(ctx context.Context, username, password string) error {
	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	if err := s.q.CreateUser(ctx, &repository.CreateUserParams{
		Username: username,
		Password: string(hashedPassword),
	}); err != nil {
		if errors.Is(database.WrapDBError(err), database.ErrUniqueConstraint) {
			return fmt.Errorf("%w: %v", ErrUserExists, username)
		}

		return fmt.Errorf("create user: %w", err)
	}

	return nil
}

// Logout logouts a user by its session ID.
func (s *Service) Logout(ctx context.Context, sessionID string) error {
	if err := s.sessionSvc.Delete(ctx, sessionID); err != nil {
		return fmt.Errorf("delete session: %w", err)
	}
	return nil
}
