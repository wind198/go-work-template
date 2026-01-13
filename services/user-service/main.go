package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/labstack/echo/v4"
	"github.com/labstack/echo/v4/middleware"
	"github.com/yourorg/shared/logger"
	"github.com/yourorg/user-service/internal/config"
	"github.com/yourorg/user-service/internal/database"
	"github.com/yourorg/user-service/internal/handlers"
	sqlcdb "github.com/yourorg/user-service/internal/sqlc_generated"
	"go.uber.org/zap"
)

func main() {
	// Load configuration
	cfg := config.Load()

	// Initialize logger
	appLogger := logger.New(cfg.Environment)
	defer appLogger.Sync()

	appLogger.Info("Starting user service",
		zap.String("port", cfg.Port),
		zap.String("environment", cfg.Environment),
	)

	// Initialize database connection
	// Auto-create database in development mode
	db, err := database.New(database.NewOptions{
		DatabaseURL:  cfg.DatabaseURL,
		Logger:       appLogger,
		AutoCreateDB: cfg.IsDevelopment(), // Only auto-create in development
	})
	if err != nil {
		appLogger.Fatal("Failed to connect to database", zap.Error(err))
	}
	defer db.Close()

	// Seed database if in development
	if cfg.IsDevelopment() {
		ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
		defer cancel()

		if err := db.SeedDatabase(database.SeedDatabaseOptions{
			Context:       ctx,
			Logger:        appLogger,
			MigrationsDir: "sql/migrations",
		}); err != nil {
			appLogger.Warn("Failed to seed database", zap.Error(err))
			// Don't fail startup if seeding fails
		}
	}

	// Initialize Echo
	e := echo.New()
	e.HideBanner = true

	// Middleware
	e.Use(middleware.Logger())
	e.Use(middleware.Recover())
	e.Use(middleware.CORS())

	// Initialize sqlc queries (pgxpool.Pool implements sqlcdb.DBTX interface)
	queries := sqlcdb.New(db.Pool)

	// Initialize handlers with sqlc-generated queries
	// *db.Queries implements handlers.Querier interface
	h := handlers.New(handlers.NewHandlerOptions{
		Logger:  appLogger,
		Queries: queries,
	})
	h.RegisterRoutes(e)

	// Start server in a goroutine
	go func() {
		address := ":" + cfg.Port
		if err := e.Start(address); err != nil && err != http.ErrServerClosed {
			appLogger.Fatal("Failed to start server", zap.Error(err))
		}
	}()

	appLogger.Info("Server started successfully", zap.String("address", ":"+cfg.Port))

	// Wait for interrupt signal to gracefully shutdown the server
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	appLogger.Info("Shutting down server...")

	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	if err := e.Shutdown(ctx); err != nil {
		log.Fatal("Server forced to shutdown:", err)
	}

	appLogger.Info("Server exited")
}
