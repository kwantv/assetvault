package server

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/kwantv/asset_vault/apps/api/internal/user"
)

type UserService interface {
	Register(ctx context.Context, email string, password string) error
}

type UserHandler struct {
	service UserService
}

func NewUserHandler(service UserService) *UserHandler {
	return &UserHandler{
		service: service,
	}
}

type registerUserRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

func (h *UserHandler) Register(w http.ResponseWriter, r *http.Request) {
	var req registerUserRequest

	r.Body = http.MaxBytesReader(w, r.Body, 1<<20)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&req); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "invalid request body",
		})
		return
	}

	var extra any
	if err := decoder.Decode(&extra); err != io.EOF {
		writeJSON(w, http.StatusBadRequest, map[string]string{
			"error": "request must contain only one JSON object",
		})
		return
	}

	err := h.service.Register(r.Context(), req.Email, req.Password)
	if err != nil {
		switch {
		case errors.Is(err, user.ErrInvalidInput):
			writeJSON(w, http.StatusBadRequest, map[string]string{
				"error": err.Error(),
			})

		case errors.Is(err, user.ErrEmailAlreadyExists):
			writeJSON(w, http.StatusConflict, map[string]string{
				"error": "email already registered",
			})

		default:
			writeJSON(w, http.StatusInternalServerError, map[string]string{
				"error": "could not register user",
			})
		}
		return
	}

	writeJSON(w, http.StatusCreated, map[string]string{
		"message": "user created successfully",
	})
}
