# Database Package

This package provides **database infrastructure** - connection management, retry logic, and utilities.

## Purpose

- **Connection Pool Management**: Creates and manages PostgreSQL connection pools
- **Retry Logic**: Exponential backoff for connection and query retries
- **Health Checks**: Connection pool health monitoring
- **SQL File Loading**: Utilities for loading and executing SQL files
- **Database Seeding**: Migration and seed data execution

## Relationship to `internal/sqlc_generated/`

- **`internal/database/`** = Infrastructure layer (connection management, retries, utilities)
- **`internal/sqlc_generated/`** = Data access layer (sqlc-generated type-safe queries)

Think of it as:
- `database` = "How to connect and manage connections"
- `sqlc_generated` = "What queries to run" (generated from SQL)

## Usage

```go
// 1. Create connection pool (infrastructure)
db, err := database.New(database.NewOptions{
    DatabaseURL: cfg.DatabaseURL,
    Logger:      logger,
})

// 2. Create queries from pool (data access)
queries := sqlcdb.New(db.Pool)  // sqlcdb is from internal/sqlc_generated

// 3. Use type-safe queries
users, err := queries.GetUsers(ctx)
```

## Libraries Used

### `github.com/cenkalti/backoff/v4`
- **Purpose**: Exponential backoff retry logic
- **Why**: Battle-tested, widely used (used by Docker, Kubernetes, etc.)
- **Features**:
  - Exponential backoff with jitter
  - Context-aware cancellation
  - Configurable intervals and max elapsed time
  - Permanent error handling (stops retrying on non-retryable errors)

## Features

### Connection Retry
- Automatic retry on startup with exponential backoff
- Configurable retry attempts and delays
- Connection pool health monitoring
- Built-in connection pool management via `pgxpool`

### Query Retry
- Automatic retry for transient connection errors
- Only retries retryable errors (connection issues, timeouts)
- Stops immediately on permanent errors (validation, constraint violations)
- Context-aware (respects cancellation)

### Error Classification
- `IsConnectionError()`: Detects connection-related errors
- `IsRetryableError()`: Identifies errors that should be retried
- Proper HTTP status codes (503 for connection errors, 500 for others)

## Configuration

Connection retry is configured via `ConnectionConfig`:
- `MaxRetries`: Number of retry attempts
- `InitialDelay`: Starting delay
- `MaxRetryDelay`: Maximum delay cap
- `HealthCheckInterval`: Pool health check frequency

Query retry is configured via `RetryConfig`:
- `MaxRetries`: Number of retry attempts
- `InitialDelay`: Starting delay (100ms default)
- `MaxDelay`: Maximum delay cap (2s default)
- `MaxElapsedTime`: Total time limit for all retries
