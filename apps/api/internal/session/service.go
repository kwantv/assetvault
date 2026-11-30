package session

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgtype"
	db "github.com/kwantv/asset_vault/apps/api/internal/database/generated"
)

const DefaultSessionDuration = 7 * 24 * time.Hour

type Service struct {
	repository *Repository
	duration   time.Duration
}

func NewService(repository *Repository) *Service {
	return &Service{repository: repository, duration: DefaultSessionDuration}
}

func (s *Service) Create(ctx context.Context, userID pgtype.UUID) (string, time.Time, error) {
	token, tokenHash, err := GenerateToken()
	if err != nil {
		return "", time.Time{}, fmt.Errorf("generate session token: %w", err)
	}

	expiresAt := time.Now().Add(s.duration)

	if err := s.repository.Create(ctx, tokenHash, userID, expiresAt); err != nil {
		return "", time.Time{}, fmt.Errorf("persist session: %w", err)
	}

	return token, expiresAt, nil
}

func (s *Service) Get(ctx context.Context, token string) (db.Session, error) {
	tokenHash, err := ParseToken(token)
	if err != nil {
		return db.Session{}, err
	}

	session, err := s.repository.Get(ctx, tokenHash)
	if err != nil {
		return db.Session{}, fmt.Errorf("retrieve session: %w", err)
	}

	return session, nil
}

func (s *Service) Delete(ctx context.Context, token string) error {
	tokenHash, err := ParseToken(token)
	if err != nil {
		return nil
	}

	if err := s.repository.Delete(ctx, tokenHash); err != nil {
		return fmt.Errorf("revoke session: %w", err)
	}

	return nil
}

func (s *Service) DeleteByUserID(ctx context.Context, userID pgtype.UUID) error {
	if err := s.repository.DeleteByUserID(ctx, userID); err != nil {
		return fmt.Errorf("revoke user sessions: %w", err)
	}

	return nil
}

func (s *Service) DeleteExpired(ctx context.Context) error {
	if err := s.repository.DeleteExpired(ctx); err != nil {
		return fmt.Errorf("clean expired sessions: %w", err)
	}

	return nil
}
