package main

import (
	"context"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/sabyabhoi/backend-template/internal/api"
	"github.com/sabyabhoi/backend-template/internal/auth"
	"github.com/sabyabhoi/backend-template/internal/config"
	"github.com/sabyabhoi/backend-template/internal/database"
	"github.com/sabyabhoi/backend-template/internal/models"
	"github.com/sabyabhoi/backend-template/internal/webhooks"
	"github.com/sabyabhoi/backend-template/pkg/logger"
)

func main() {
	// Initialize default logger
	log := logger.Default()
	log.Info().Msg("Starting backend server...")

	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to load configuration")
	}

	// Reinitialize logger with configuration
	log = logger.New(logger.Config{
		Level:       cfg.Log.Level,
		Development: cfg.Log.Level == "debug",
	})

	// Connect to database
	db, err := database.New(&cfg.Database, log)
	if err != nil {
		log.Fatal().Err(err).Msg("Failed to connect to database")
	}
	defer db.Close()

	// Initialize sqlc queries
	queries := models.New(db.DB)

	// Initialize services
	jwtService := auth.NewJWTService(&cfg.JWT)
	oauthService := auth.NewOAuthService(&cfg.OAuth)

	// Initialize webhook processor
	validator := webhooks.NewSignatureValidator()
	processor := webhooks.NewProcessor(queries, validator, log)

	// Register default webhook handler (can be extended with custom handlers)
	defaultHandler := webhooks.NewDefaultHandler(log)
	processor.RegisterHandler("default", defaultHandler)

	// Setup router
	router := api.NewRouter(cfg, queries, jwtService, oauthService, processor, log)
	engine := router.Setup()

	// Create HTTP server
	addr := cfg.Server.Host + ":" + cfg.Server.Port
	srv := &http.Server{
		Addr:         addr,
		Handler:      engine,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	// Start server in a goroutine
	go func() {
		log.Info().Str("address", addr).Msg("Server listening")
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatal().Err(err).Msg("Server failed")
		}
	}()

	// Wait for interrupt signal to gracefully shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	log.Info().Msg("Shutting down server...")

	// Create a deadline for shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Attempt graceful shutdown
	if err := srv.Shutdown(ctx); err != nil {
		log.Error().Err(err).Msg("Server forced to shutdown")
	}

	log.Info().Msg("Server exited")
}
