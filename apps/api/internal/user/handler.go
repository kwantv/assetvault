package user

import (
	"context"
	"errors"
	"net/http"

	"github.com/kwantv/asset_vault/apps/api/internal/httpx"
)

type UserService interface {
	Register(ctx context.Context, email string, password string) error
}

type Handler struct {
	service UserService
}

func NewHandler(service UserService) *Handler {
	return &Handler{service: service}
}

func (h *Handler) Register(w http.ResponseWriter, r *http.Request) error {
	req, err := httpx.DecodeJSON[registerUserRequest](w, r)
	if err != nil {
		return err
	}

	if errs := req.validate(); len(errs) > 0 {
		return httpx.InvalidRequestData(errs)
	}

	err = h.service.Register(r.Context(), req.Email, req.Password)
	if errors.Is(err, ErrInvalidInput) {
		return &httpx.APIError{
			Status: http.StatusUnprocessableEntity,
			Msg:    err.Error(),
		}
	}

	if errors.Is(err, ErrEmailAlreadyExists) {
		return &httpx.APIError{
			Status: http.StatusConflict,
			Msg:    "email already registered",
		}
	}

	if err != nil {
		return err
	}

	return httpx.WriteJSON(w, http.StatusCreated, map[string]string{
		"msg": "user created successfully",
	})
}
