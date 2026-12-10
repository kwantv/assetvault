package auth

import (
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5"
	"github.com/kwantv/asset_vault/apps/api/internal/authctx"
	"github.com/kwantv/asset_vault/apps/api/internal/httpx"
	"github.com/kwantv/asset_vault/apps/api/internal/session"
)

type Middleware struct {
	sessions *session.Service
}

func NewMiddleware(sessions *session.Service) *Middleware {
	return &Middleware{sessions: sessions}
}

func (m *Middleware) Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie(sessionCookieName)
		if err != nil {
			next.ServeHTTP(w, r)
			return
		}

		sessionRecord, err := m.sessions.Get(r.Context(), cookie.Value)
		if errors.Is(err, pgx.ErrNoRows) || errors.Is(err, session.ErrInvalidToken) {
			next.ServeHTTP(w, r)
			return
		}
		if err != nil {
			_ = httpx.WriteJSON(w, http.StatusInternalServerError, map[string]string{
				"msg": "could not authenticate session",
			})
			return
		}

		ctx := authctx.WithUserID(r.Context(), sessionRecord.UserID)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}

func RequireAuth(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if _, ok := authctx.UserIDFromContext(r.Context()); !ok {
			_ = httpx.WriteJSON(w, http.StatusUnauthorized, map[string]string{
				"msg": "authentication required",
			})
			return
		}

		next.ServeHTTP(w, r)
	})
}
