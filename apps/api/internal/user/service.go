package user

import (
	"context"
	"errors"
	"fmt"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/kwantv/asset_vault/apps/api/internal/auth"
	db "github.com/kwantv/asset_vault/apps/api/internal/database/generated"
)

var ErrEmailAlreadyExists = errors.New("email already registered")
var ErrInvalidInput = errors.New("invalid user input")
var ErrInvalidCredentials = errors.New("invalid email or password")
var ErrUserNotFound = errors.New("user not found")

type Profile struct {
	ID        string    `json:"id"`
	Email     string    `json:"email"`
	CreatedAt time.Time `json:"created_at"`
}

type UserRepository interface {
	Create(ctx context.Context, email string, passwordHash string) (db.User, error)
	GetByEmail(ctx context.Context, email string) (db.User, error)
	GetByID(ctx context.Context, id pgtype.UUID) (db.User, error)
	ChangePassword(ctx context.Context, id pgtype.UUID, currentPasswordHash string, newPasswordHash string) error
}

type Service struct {
	repository UserRepository
}

func NewService(repository UserRepository) *Service {
	return &Service{
		repository: repository,
	}
}

func (s *Service) Register(ctx context.Context, email string, password string) error {
	email = strings.ToLower(strings.TrimSpace(email))

	address, err := mail.ParseAddress(email)
	if err != nil {
		return fmt.Errorf("%w: invalid email", ErrInvalidInput)
	}
	email = strings.ToLower(address.Address)

	if err := validatePassword(password); err != nil {
		return err
	}

	passwordHash, err := auth.HashPassword(password)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	_, err = s.repository.Create(ctx, email, passwordHash)
	if err != nil {
		var pgErr *pgconn.PgError

		if errors.As(err, &pgErr) &&
			pgErr.Code == "23505" && pgErr.ConstraintName == "users_email_lower_unique_idx" {
			return ErrEmailAlreadyExists
		}

		return fmt.Errorf("register user: %w", err)
	}

	return nil
}

func (s *Service) Authenticate(ctx context.Context, email string, password string) (pgtype.UUID, error) {
	email = strings.ToLower(strings.TrimSpace(email))

	address, err := mail.ParseAddress(email)
	if err != nil {
		return pgtype.UUID{}, ErrInvalidCredentials
	}

	email = strings.ToLower(address.Address)

	account, err := s.repository.GetByEmail(ctx, email)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return pgtype.UUID{}, ErrInvalidCredentials
		}
		return pgtype.UUID{}, fmt.Errorf("get user for authentication: %w", err)
	}

	if !account.PasswordHash.Valid {
		return pgtype.UUID{}, fmt.Errorf("user has no password hash")
	}

	valid, err := auth.VerifyPassword(password, account.PasswordHash.String)
	if err != nil {
		return pgtype.UUID{}, fmt.Errorf("verify password: %w", err)
	}

	if !valid {
		return pgtype.UUID{}, ErrInvalidCredentials
	}

	return account.ID, nil
}

func (s *Service) GetByID(ctx context.Context, id pgtype.UUID) (Profile, error) {
	account, err := s.repository.GetByID(ctx, id)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return Profile{}, ErrUserNotFound
		}

		return Profile{}, fmt.Errorf("get user profile: %w", err)
	}

	return Profile{
		ID:        account.ID.String(),
		Email:     account.Email,
		CreatedAt: account.CreatedAt.Time,
	}, nil
}

func (s *Service) ChangePassword(ctx context.Context, userID pgtype.UUID, currentPassword string, newPassword string) error {
	account, err := s.repository.GetByID(ctx, userID)
	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return ErrUserNotFound
		}
		return fmt.Errorf("get user for password change: %w", err)
	}

	if !account.PasswordHash.Valid {
		return ErrInvalidCredentials
	}

	valid, err := auth.VerifyPassword(currentPassword, account.PasswordHash.String)
	if err != nil {
		return fmt.Errorf("verify current password: %w", err)
	}

	if !valid {
		return ErrInvalidCredentials
	}

	if err := validatePassword(newPassword); err != nil {
		return ErrInvalidInput
	}

	newPasswordHash, err := auth.HashPassword(newPassword)
	if err != nil {
		return fmt.Errorf("hash new password: %w", err)
	}

	if err := s.repository.ChangePassword(ctx, userID, account.PasswordHash.String, newPasswordHash); err != nil {
		return fmt.Errorf("change password: %w", err)
	}

	return nil
}

func validatePassword(password string) error {
	if utf8.RuneCountInString(password) < 12 {
		return fmt.Errorf("%w: password must contain at least 12 characters", ErrInvalidInput)
	}

	if len(password) > 1024 {
		return fmt.Errorf("%w: password is too long", ErrInvalidInput)
	}

	return nil
}
