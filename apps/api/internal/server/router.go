package server

import (
	"context"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/cors"

	"github.com/kwantv/asset_vault/apps/api/internal/asset"
	"github.com/kwantv/asset_vault/apps/api/internal/auth"
	"github.com/kwantv/asset_vault/apps/api/internal/httpx"
	"github.com/kwantv/asset_vault/apps/api/internal/user"
)

type DBPinger interface {
	Ping(ctx context.Context) error
}

func NewRouter(
	db DBPinger,
	userHandler *user.Handler,
	authHandler *auth.Handler,
	authMiddleware *auth.Middleware,
	assetHandler *asset.Handler,
	frontendOrigin string,
) http.Handler {
	router := chi.NewRouter()

	middleware.DefaultLogger = middleware.RequestLogger(&middleware.DefaultLogFormatter{
		Logger:  log.New(os.Stdout, "", log.LstdFlags),
		NoColor: false,
	})
	router.Use(middleware.Logger)
	router.Use(middleware.Recoverer)

	router.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{frontendOrigin},
		AllowedMethods:   []string{"GET", "HEAD", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Content-Type", "X-CSRF-Token"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	router.Use(ValidateOrigin(frontendOrigin))

	router.Get("/health", healthHandler)
	router.Get("/ready", readinessHandler(db))

	router.Route("/api/v1", func(r chi.Router) {
		r.Mount("/users", user.Routes(userHandler))
		r.Mount("/auth", auth.Routes(authHandler, authMiddleware))

		r.Group(func(r chi.Router) {
			r.Use(authMiddleware.Authenticate)
			r.Use(auth.RequireAuth)

			r.Mount("/assets", asset.Routes(assetHandler))
		})
	})

	return router
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	_ = httpx.WriteJSON(w, http.StatusOK, map[string]string{
		"msg": "healthy",
	})
}

func readinessHandler(db DBPinger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		if err := db.Ping(ctx); err != nil {
			log.Printf("readiness check failed: %v", err)

			_ = httpx.WriteJSON(w, http.StatusServiceUnavailable, map[string]string{
				"msg": "database disconnected",
			})
			return
		}

		_ = httpx.WriteJSON(w, http.StatusOK, map[string]string{
			"msg": "ready",
		})
	}
}
