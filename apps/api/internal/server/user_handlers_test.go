package server

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/kwantv/asset_vault/apps/api/internal/user"
)

type fakeUserService struct {
	registerCalled bool
	email          string
	password       string
	registerErr    error
}

func (f *fakeUserService) Register(
	_ context.Context,
	email string,
	password string,
) error {
	f.registerCalled = true
	f.email = email
	f.password = password

	return f.registerErr
}

func TestUserHandlerRegister(t *testing.T) {
	tests := []struct {
		name           string
		body           string
		serviceErr     error
		expectedStatus int
		expectCall     bool
	}{
		{
			name:           "successful registration",
			body:           `{"email":"alex@example.com","password":"my-secure-password"}`,
			expectedStatus: http.StatusCreated,
			expectCall:     true,
		},
		{
			name:           "invalid JSON",
			body:           `{"email":`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "unknown JSON field",
			body:           `{"email":"alex@example.com","password":"my-secure-password","role":"admin"}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "multiple JSON objects",
			body:           `{"email":"alex@example.com","password":"my-secure-password"} {"extra":true}`,
			expectedStatus: http.StatusBadRequest,
		},
		{
			name:           "invalid input",
			body:           `{"email":"invalid","password":"my-secure-password"}`,
			serviceErr:     user.ErrInvalidInput,
			expectedStatus: http.StatusBadRequest,
			expectCall:     true,
		},
		{
			name:           "duplicate email",
			body:           `{"email":"alex@example.com","password":"my-secure-password"}`,
			serviceErr:     user.ErrEmailAlreadyExists,
			expectedStatus: http.StatusConflict,
			expectCall:     true,
		},
		{
			name:           "unexpected service error",
			body:           `{"email":"alex@example.com","password":"my-secure-password"}`,
			serviceErr:     errors.New("database connection failed"),
			expectedStatus: http.StatusInternalServerError,
			expectCall:     true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			service := &fakeUserService{
				registerErr: tt.serviceErr,
			}

			handler := NewUserHandler(service)

			request := httptest.NewRequest(
				http.MethodPost,
				"/api/v1/users",
				strings.NewReader(tt.body),
			)

			recorder := httptest.NewRecorder()

			handler.Register(recorder, request)

			if recorder.Code != tt.expectedStatus {
				t.Fatalf(
					"expected status %d, got %d; body: %s",
					tt.expectedStatus,
					recorder.Code,
					recorder.Body.String(),
				)
			}

			if service.registerCalled != tt.expectCall {
				t.Fatalf(
					"expected registerCalled=%v, got %v",
					tt.expectCall,
					service.registerCalled,
				)
			}

			if service.registerCalled {
				if service.email == "" {
					t.Error("service received an empty email")
				}

				if service.password == "" {
					t.Error("service received an empty password")
				}
			}
		})
	}
}

func TestUserHandlerRegisterRejectsOversizedBody(t *testing.T) {
	service := &fakeUserService{}
	handler := NewUserHandler(service)

	body := `{"email":"alex@example.com","password":"` +
		strings.Repeat("a", 1<<20) + `"}`

	request := httptest.NewRequest(
		http.MethodPost,
		"/api/v1/users",
		strings.NewReader(body),
	)

	recorder := httptest.NewRecorder()

	handler.Register(recorder, request)

	if recorder.Code != http.StatusBadRequest {
		t.Fatalf(
			"expected status %d, got %d",
			http.StatusBadRequest,
			recorder.Code,
		)
	}

	if service.registerCalled {
		t.Fatal("service should not be called for oversized requests")
	}
}
