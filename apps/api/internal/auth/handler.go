package auth

import (
	"errors"
	"net/http"
	"time"

	"github.com/kwantv/asset_vault/apps/api/internal/authctx"
	"github.com/kwantv/asset_vault/apps/api/internal/httpx"
	"github.com/kwantv/asset_vault/apps/api/internal/session"
	"github.com/kwantv/asset_vault/apps/api/internal/user"
)

const sessionCookieName = "assetvault_session"

type Handler struct {
	users         *user.Service
	sessions      *session.Service
	secureCookies bool
}

func NewHandler(
	users *user.Service,
	sessions *session.Service,
	secureCookies bool,
) *Handler {
	return &Handler{
		users:         users,
		sessions:      sessions,
		secureCookies: secureCookies,
	}
}

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) error {
	req, err := httpx.DecodeJSON[loginRequest](w, r)
	if err != nil {
		return err
	}

	if errs := req.validate(); len(errs) > 0 {
		return httpx.InvalidRequestData(errs)
	}

	userID, err := h.users.Authenticate(r.Context(), req.Email, req.Password)
	if errors.Is(err, user.ErrInvalidCredentials) {
		return &httpx.APIError{
			Status: http.StatusUnauthorized,
			Msg:    "invalid email or password",
		}
	}
	if err != nil {
		return err
	}

	token, expiresAt, err := h.sessions.Create(r.Context(), userID)
	if err != nil {
		return err
	}

	http.SetCookie(w, &http.Cookie{
		Name:     sessionCookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   h.secureCookies,
		SameSite: http.SameSiteLaxMode,
		Expires:  expiresAt,
		MaxAge:   int(time.Until(expiresAt).Seconds()),
	})

	return httpx.WriteJSON(w, http.StatusOK, map[string]string{
		"msg": "authenticated successfully",
	})
}

func (h *Handler) Me(w http.ResponseWriter, r *http.Request) error {
	userID, ok := authctx.UserIDFromContext(r.Context())
	if !ok {
		return &httpx.APIError{
			Status: http.StatusUnauthorized,
			Msg:    "authentication required",
		}
	}

	profile, err := h.users.GetByID(r.Context(), userID)
	if errors.Is(err, user.ErrUserNotFound) {
		return &httpx.APIError{
			Status: http.StatusUnauthorized,
			Msg:    "authentication required",
		}
	}
	if err != nil {
		return err
	}

	return httpx.WriteJSON(w, http.StatusOK, profile)
}

func (h *Handler) Logout(w http.ResponseWriter, r *http.Request) error {
	http.SetCookie(w, expiredSessionCookie(h.secureCookies))

	if cookie, err := r.Cookie(sessionCookieName); err == nil {
		if err := h.sessions.Delete(r.Context(), cookie.Value); err != nil {
			return err
		}
	}

	w.WriteHeader(http.StatusNoContent)
	return nil
}

func (h *Handler) ChangePassword(w http.ResponseWriter, r *http.Request) error {
	userID, ok := authctx.UserIDFromContext(r.Context())
	if !ok {
		return &httpx.APIError{
			Status: http.StatusUnauthorized,
			Msg:    "authentication required",
		}
	}

	req, err := httpx.DecodeJSON[changePasswordRequest](w, r)
	if err != nil {
		return err
	}

	if errs := req.validate(); len(errs) > 0 {
		return httpx.InvalidRequestData(errs)
	}

	err = h.users.ChangePassword(
		r.Context(),
		userID,
		req.CurrentPassword,
		req.NewPassword,
	)

	switch {
	case errors.Is(err, user.ErrInvalidCredentials):
		return &httpx.APIError{
			Status: http.StatusUnauthorized,
			Msg:    "current password is incorrect",
		}
	case errors.Is(err, user.ErrInvalidInput):
		return &httpx.APIError{
			Status: http.StatusUnprocessableEntity,
			Msg:    "new password does not meet requirements",
		}
	case err != nil:
		return err
	}

	http.SetCookie(w, expiredSessionCookie(h.secureCookies))
	w.WriteHeader(http.StatusNoContent)
	return nil
}

func expiredSessionCookie(secure bool) *http.Cookie {
	return &http.Cookie{
		Name:     sessionCookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
		Expires:  time.Unix(1, 0),
		MaxAge:   -1,
	}
}
