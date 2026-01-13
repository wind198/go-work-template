package database

import (
	"context"
	"errors"
	"fmt"
	"net/url"
	"strings"
	"time"

	"github.com/cenkalti/backoff/v4"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"
)

// Logger interface for database operations
type Logger interface {
	Info(msg string, fields ...zap.Field)
	Error(msg string, fields ...zap.Field)
	Warn(msg string, fields ...zap.Field)
}

// DB wraps the database connection pool
type DB struct {
	Pool *pgxpool.Pool
}

// ConnectionConfig holds retry configuration
type ConnectionConfig struct {
	MaxRetries          int
	RetryDelay          time.Duration
	MaxRetryDelay       time.Duration
	InitialDelay        time.Duration
	HealthCheckInterval time.Duration
}

// DefaultConnectionConfig returns sensible defaults for connection retry
func DefaultConnectionConfig() ConnectionConfig {
	return ConnectionConfig{
		MaxRetries:          5,
		RetryDelay:          time.Second,
		MaxRetryDelay:       30 * time.Second,
		InitialDelay:        time.Second,
		HealthCheckInterval: 30 * time.Second,
	}
}

// NewOptions holds options for creating a new database connection
type NewOptions struct {
	DatabaseURL  string
	Logger       Logger
	Config       ConnectionConfig
	AutoCreateDB bool // If true, automatically create database if it doesn't exist
}

// New creates a new database connection pool with retry logic
func New(opts NewOptions) (*DB, error) {
	// Apply defaults if not provided
	if opts.Config.MaxRetries == 0 {
		opts.Config = DefaultConnectionConfig()
	}

	// Auto-create database if enabled and it doesn't exist
	if opts.AutoCreateDB {
		if err := ensureDatabaseExists(opts.DatabaseURL, opts.Logger); err != nil {
			return nil, fmt.Errorf("failed to ensure database exists: %w", err)
		}
	}

	poolConfig, err := pgxpool.ParseConfig(opts.DatabaseURL)
	if err != nil {
		return nil, fmt.Errorf("failed to parse database URL: %w", err)
	}

	// Configure connection pool settings for better resilience
	poolConfig.MaxConns = 25
	poolConfig.MinConns = 5
	poolConfig.MaxConnLifetime = time.Hour
	poolConfig.MaxConnIdleTime = 30 * time.Minute
	poolConfig.HealthCheckPeriod = opts.Config.HealthCheckInterval

	var pool *pgxpool.Pool

	// Configure exponential backoff retry
	backoffConfig := backoff.NewExponentialBackOff()
	backoffConfig.InitialInterval = opts.Config.InitialDelay
	backoffConfig.MaxInterval = opts.Config.MaxRetryDelay
	backoffConfig.MaxElapsedTime = time.Duration(opts.Config.MaxRetries+1) * opts.Config.MaxRetryDelay
	backoffConfig.Reset()

	// Retry connection with exponential backoff using backoff package
	operation := func() error {
		var err error
		pool, err = pgxpool.NewWithConfig(context.Background(), poolConfig)
		if err != nil {
			opts.Logger.Warn("Failed to create connection pool", zap.Error(err))
			return err
		}

		// Test the connection with timeout
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()

		err = pool.Ping(ctx)
		if err != nil {
			opts.Logger.Warn("Failed to ping database", zap.Error(err))
			pool.Close()
			return err
		}

		return nil
	}

	// Use backoff package for retry logic
	err = backoff.Retry(operation, backoffConfig)
	if err != nil {
		return nil, fmt.Errorf("failed to connect to database: %w", err)
	}

	opts.Logger.Info("Database connection established")
	return &DB{Pool: pool}, nil
}

// IsConnectionError checks if an error is a connection-related error that might be retryable
func IsConnectionError(err error) bool {
	if err == nil {
		return false
	}

	// Check for common connection error messages
	errMsg := err.Error()
	connectionErrors := []string{
		"connection refused",
		"connection reset",
		"connection closed",
		"broken pipe",
		"no connection",
		"network is unreachable",
		"timeout",
		"context deadline exceeded",
		"EOF",
	}

	for _, connErr := range connectionErrors {
		if contains(errMsg, connErr) {
			return true
		}
	}

	return false
}

// IsRetryableError checks if an error is retryable (connection errors, timeouts, etc.)
func IsRetryableError(err error) bool {
	if err == nil {
		return false
	}

	// Connection errors are retryable
	if IsConnectionError(err) {
		return true
	}

	// Context timeout/cancellation might be retryable
	if errors.Is(err, context.DeadlineExceeded) || errors.Is(err, context.Canceled) {
		return true
	}

	return false
}

// contains checks if a string contains a substring (case-insensitive)
func contains(s, substr string) bool {
	return len(s) >= len(substr) && (s == substr ||
		(len(s) > len(substr) && containsHelper(s, substr)))
}

func containsHelper(s, substr string) bool {
	for i := 0; i <= len(s)-len(substr); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

// Health checks the database connection health
func (db *DB) Health(ctx context.Context) error {
	if db.Pool == nil {
		return fmt.Errorf("database pool is nil")
	}
	return db.Pool.Ping(ctx)
}

// Close closes the database connection pool
func (db *DB) Close() {
	if db.Pool != nil {
		db.Pool.Close()
	}
}

// ensureDatabaseExists connects to the default postgres database and creates the target database if it doesn't exist
func ensureDatabaseExists(databaseURL string, logger Logger) error {
	// Parse the database URL to extract components
	parsedURL, err := url.Parse(databaseURL)
	if err != nil {
		return fmt.Errorf("failed to parse database URL: %w", err)
	}

	// Extract database name from path
	dbName := strings.TrimPrefix(parsedURL.Path, "/")
	if dbName == "" {
		return fmt.Errorf("database name not found in URL")
	}

	// Create a connection URL to the default "postgres" database by replacing the database name in the path with "postgres"
	parsedURL.Path = "/postgres"
	defaultDBURL := parsedURL.String()

	logger.Info("Checking if database exists", zap.String("database", dbName))

	// Connect to the default "postgres" database
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	// cancel the context if the function returns
	defer cancel()

	conn, err := pgx.Connect(ctx, defaultDBURL)
	if err != nil {
		return fmt.Errorf("failed to connect to postgres database: %w", err)
	}
	// close the connection when function completes
	defer conn.Close(ctx)

	// Check if the database in DATABASE_URL exists
	var exists bool
	checkQuery := `SELECT EXISTS(SELECT 1 FROM pg_database WHERE datname = $1)`
	err = conn.QueryRow(ctx, checkQuery, dbName).Scan(&exists)
	if err != nil {
		return fmt.Errorf("failed to check if database exists: %w", err)
	}

	if exists {
		logger.Info("Database already exists", zap.String("database", dbName))
		return nil
	}

	// Database doesn't exist, create it
	logger.Info("Creating database", zap.String("database", dbName))

	// Note: PostgreSQL doesn't support IF NOT EXISTS in CREATE DATABASE
	// We need to terminate all connections to the database first (if any)
	// For simplicity, we'll just try to create it and handle the error if it already exists
	// Use pgx.Identifier to properly quote the database name (prevents SQL injection)
	quotedDBName := pgx.Identifier{dbName}.Sanitize()
	createQuery := fmt.Sprintf(`CREATE DATABASE %s`, quotedDBName)
	_, err = conn.Exec(ctx, createQuery)
	if err != nil {
		// Check if error is because database already exists (race condition)
		if strings.Contains(err.Error(), "already exists") {
			logger.Info("Database was created by another process", zap.String("database", dbName))
			return nil
		}
		return fmt.Errorf("failed to create database: %w", err)
	}

	logger.Info("Database created successfully", zap.String("database", dbName))
	return nil
}
