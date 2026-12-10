package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/kwantv/asset_vault/apps/api/internal/asset"
	"github.com/kwantv/asset_vault/apps/api/internal/auth"
	"github.com/kwantv/asset_vault/apps/api/internal/config"
	"github.com/kwantv/asset_vault/apps/api/internal/database"
	"github.com/kwantv/asset_vault/apps/api/internal/server"
	"github.com/kwantv/asset_vault/apps/api/internal/session"
	"github.com/kwantv/asset_vault/apps/api/internal/storage"
	"github.com/kwantv/asset_vault/apps/api/internal/user"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	// Load config
	cfg, err := config.Load()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	// Connect to postgresql
	dbCtx, cancelDB := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancelDB()

	pool, err := database.NewPostgres(dbCtx, cfg.DatabaseURL)
	if err != nil {
		return fmt.Errorf("initialize database: %w", err)
	}
	defer pool.Close()

	log.Println("connected to postgreSQL")

	// User dependencies
	userRepository := user.NewRepository(pool)
	userService := user.NewService(userRepository)
	userHandler := user.NewHandler(userService)

	// Session dependencies
	sessionRepository := session.NewRepository(pool)
	sessionService := session.NewService(sessionRepository)

	// Auth handler
	authHandler := auth.NewHandler(userService, sessionService, cfg.CookieSecure)
	authMiddleware := auth.NewMiddleware(sessionService)

	assetStorage := storage.NewLocal(cfg.AssetStoragePath)

	assetRepository := asset.NewRepository(pool)
	assetService := asset.NewService(assetRepository, assetStorage)
	assetHandler := asset.NewHandler(assetService)

	// HTTP server
	router := server.NewRouter(pool, userHandler, authHandler, authMiddleware, assetHandler, cfg.FrontendOrigin)
	app := server.New(router, cfg.Port)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Start session cleanup
	go sessionService.RunCleanup(ctx, session.SessionCleanupInterval)

	// Start HTTP server in the background
	serverErrors := make(chan error, 1)

	go func() {
		serverErrors <- app.Start()
	}()

	log.Printf("Assetvault API running on %s", cfg.Port)

	// Wait for either a server error or a shutdown signal.
	select {
	case err := <-serverErrors:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			return fmt.Errorf("HTTP server: %w", err)
		}
		return nil

	case <-ctx.Done():
		log.Println("shutdown signal received")
	}

	shutdownCtx, cancelShutdown := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelShutdown()

	if err := app.ShutDown(shutdownCtx); err != nil {
		return fmt.Errorf("shutdown HTTP server: %w", err)
	}

	log.Println("Assetvault API stopped")

	return nil
}
