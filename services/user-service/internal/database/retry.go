package database

import (
	"context"
	"fmt"
	"time"

	"github.com/cenkalti/backoff/v4"
	"go.uber.org/zap"
)

// RetryConfig holds retry configuration for queries
type RetryConfig struct {
	MaxRetries    int
	InitialDelay  time.Duration
	MaxDelay      time.Duration
	MaxElapsedTime time.Duration
}

// DefaultRetryConfig returns sensible defaults for query retries
func DefaultRetryConfig() RetryConfig {
	return RetryConfig{
		MaxRetries:     3,
		InitialDelay:  100 * time.Millisecond,
		MaxDelay:       2 * time.Second,
		MaxElapsedTime: 5 * time.Second,
	}
}

// RetryableFunc is a function that can be retried
type RetryableFunc func(ctx context.Context) error

// RetryOptions holds options for retrying an operation
type RetryOptions struct {
	Context context.Context
	Logger  Logger
	Config  RetryConfig
	Func    RetryableFunc
}

// Retry executes a function with retry logic for connection errors using backoff package
func Retry(opts RetryOptions) error {
	// Apply defaults if not provided
	if opts.Config.MaxRetries == 0 {
		opts.Config = DefaultRetryConfig()
	}

	backoffConfig := backoff.NewExponentialBackOff()
	backoffConfig.InitialInterval = opts.Config.InitialDelay
	backoffConfig.MaxInterval = opts.Config.MaxDelay
	backoffConfig.MaxElapsedTime = opts.Config.MaxElapsedTime
	backoffConfig.Reset()

	// Create a context-aware backoff
	backoffCtx := backoff.WithContext(backoffConfig, opts.Context)

	operation := func() error {
		err := opts.Func(opts.Context)
		if err != nil && IsRetryableError(err) {
			opts.Logger.Warn("Retrying database operation", zap.Error(err))
			return err
		}
		// If not retryable, stop retrying
		if err != nil {
			return backoff.Permanent(err)
		}
		return nil
	}

	return backoff.Retry(operation, backoffCtx)
}

// RetryableFuncWithResult is a function that returns a result and can be retried
type RetryableFuncWithResult[T any] func(ctx context.Context) (T, error)

// RetryWithResultOptions holds options for retrying an operation with result
type RetryWithResultOptions[T any] struct {
	Context context.Context
	Logger  Logger
	Config  RetryConfig
	Func    RetryableFuncWithResult[T]
}

// RetryWithResult executes a function with retry logic and returns the result
func RetryWithResult[T any](opts RetryWithResultOptions[T]) (T, error) {
	var zero T
	
	// Apply defaults if not provided
	if opts.Config.MaxRetries == 0 {
		opts.Config = DefaultRetryConfig()
	}

	backoffConfig := backoff.NewExponentialBackOff()
	backoffConfig.InitialInterval = opts.Config.InitialDelay
	backoffConfig.MaxInterval = opts.Config.MaxDelay
	backoffConfig.MaxElapsedTime = opts.Config.MaxElapsedTime
	backoffConfig.Reset()

	// Create a context-aware backoff
	backoffCtx := backoff.WithContext(backoffConfig, opts.Context)

	var result T
	var lastErr error

	operation := func() error {
		var err error
		result, err = opts.Func(opts.Context)
		if err != nil && IsRetryableError(err) {
			opts.Logger.Warn("Retrying database operation", zap.Error(err))
			lastErr = err
			return err
		}
		// If not retryable, stop retrying
		if err != nil {
			lastErr = err
			return backoff.Permanent(err)
		}
		return nil
	}

	err := backoff.Retry(operation, backoffCtx)
	if err != nil {
		return zero, fmt.Errorf("operation failed: %w", lastErr)
	}

	return result, nil
}
