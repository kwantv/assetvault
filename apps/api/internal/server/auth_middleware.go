package server

import (
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/kwantv/asset_vault/apps/api/internal/session"
)

type AuthMiddleware struct {
	sessions *session.Service
}

func NewAuthMiddleware(sessions *session.Service) *AuthMiddleware {
	return &AuthMiddleware{sessions: sessions}
}

func (m *AuthMiddleware) Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(sessionCookieName)
		if err != nil {
			next.ServeHTTP(w, r)
			return
		}

		sessionRecord, err := m.sessions.Get(r.Context(), cookie.Value)
		if err != nil {
			if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, session.ErrInvalidToken) {
				next.ServeHTTP(w, r)
				return
			}

			writeJSON(w, http.StatusInternalServerError, map[string]string{
				"error": "could not authenticate session",
			})
			return
		}

		ctx := withUserID(r.Context(), sessionRecord.UserID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := userIDFromContext(r.Context()); !ok {
			writeJSON(w, http.StatusUnauthorized, map[string]string{
				"error": "authentication required",
			})
			return
		}

		next.ServeHTTP(w, r)
	})
}
