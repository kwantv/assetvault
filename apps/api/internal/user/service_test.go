package user

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/kwantv/asset_vault/apps/api/internal/auth"
	db "github.com/kwantv/asset_vault/apps/api/internal/database/generated"
)

// fakeUserRepository implements UserRepository for testing.
type fakeUserRepository struct {
	createCalled        bool
	createdEmail        string
	createdPasswordHash string
	createErr           error
}

func (f *fakeUserRepository) Create(
	ctx context.Context,
	email string,
	passwordHash string,
) (db.User, error) {
	f.createCalled = true
	f.createdEmail = email
	f.createdPasswordHash = passwordHash

	return db.User{}, f.createErr
}

func (f *fakeUserRepository) GetByEmail(
	ctx context.Context,
	email string,
) (db.User, error) {
	return db.User{}, nil
}

func (f *fakeUserRepository) GetByID(context.Context, pgtype.UUID) (db.User, error)
func (f *fakeUserRepository) ChangePassword(ctx context.Context, id pgtype.UUID, currentPasswordHash string, newPasswordHash string) error

func TestRegisterRejectsInvalidInput(t *testing.T) {
	tests := []struct {
		name     string
		email    string
		password string
	}{
		{
			name:     "invalid email",
			email:    "not-an-email",
			password: "my-secure-password",
		},
		{
			name:     "password too short",
			email:    "alex@example.com",
			password: "short",
		},
		{
			name:     "password too long",
			email:    "alex@example.com",
			password: strings.Repeat("a", 1025),
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			repository := &fakeUserRepository{}
			service := NewService(repository)

			err := service.Register(
				context.Background(),
				tt.email,
				tt.password,
			)

			if !errors.Is(err, ErrInvalidInput) {
				t.Fatalf("expected ErrInvalidInput, got %v", err)
			}

			if repository.createCalled {
				t.Fatal("repository.Create() should not be called for invalid input")
			}
		})
	}
}

func TestRegisterNormalizesEmailAndHashesPassword(t *testing.T) {
	repository := &fakeUserRepository{}
	service := NewService(repository)

	email := "  ALEX@EXAMPLE.COM  "
	password := "my-secure-password"

	err := service.Register(
		context.Background(),
		email,
		password,
	)
	if err != nil {
		t.Fatalf("Register() returned an error: %v", err)
	}

	if !repository.createCalled {
		t.Fatal("repository.Create() was not called")
	}

	if repository.createdEmail != "alex@example.com" {
		t.Errorf(
			"expected normalized email %q, got %q",
			"alex@example.com",
			repository.createdEmail,
		)
	}

	if repository.createdPasswordHash == "" {
		t.Fatal("repository received an empty password hash")
	}

	if repository.createdPasswordHash == password {
		t.Fatal("repository received the plaintext password")
	}

	match, err := auth.VerifyPassword(
		password,
		repository.createdPasswordHash,
	)
	if err != nil {
		t.Fatalf("VerifyPassword() returned an error: %v", err)
	}

	if !match {
		t.Fatal("stored password hash does not match the original password")
	}
}

func TestRegisterMapsDuplicateEmailError(t *testing.T) {
	repository := &fakeUserRepository{
		createErr: &pgconn.PgError{
			Code:           "23505",
			ConstraintName: "users_email_lower_unique_idx",
		},
	}

	service := NewService(repository)

	err := service.Register(
		context.Background(),
		"alex@example.com",
		"my-secure-password",
	)

	if !errors.Is(err, ErrEmailAlreadyExists) {
		t.Fatalf(
			"expected ErrEmailAlreadyExists, got %v",
			err,
		)
	}
}

func TestRegisterReturnsUnexpectedRepositoryError(t *testing.T) {
	databaseErr := errors.New("database connection failed")

	repository := &fakeUserRepository{
		createErr: databaseErr,
	}

	service := NewService(repository)

	err := service.Register(
		context.Background(),
		"alex@example.com",
		"my-secure-password",
	)

	if err == nil {
		t.Fatal("expected an error, got nil")
	}

	if !errors.Is(err, databaseErr) {
		t.Fatalf(
			"expected wrapped database error, got %v",
			err,
		)
	}
}
