package database

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/jackc/pgx/v5"
	"go.uber.org/zap"
)

// LoadSQLFile loads a SQL file and returns its contents
func LoadSQLFile(filePath string) (string, error) {
	content, err := os.ReadFile(filePath)
	if err != nil {
		return "", fmt.Errorf("failed to read SQL file %s: %w", filePath, err)
	}
	return string(content), nil
}

// ExecuteSQLFile executes a SQL file with optional parameters
// Parameters are replaced using $1, $2, etc. placeholders
func (db *DB) ExecuteSQLFile(ctx context.Context, filePath string, args ...interface{}) error {
	sql, err := LoadSQLFile(filePath)
	if err != nil {
		return err
	}

	_, err = db.Pool.Exec(ctx, sql, args...)
	if err != nil {
		return fmt.Errorf("failed to execute SQL file %s: %w", filePath, err)
	}

	return nil
}

// QuerySQLFile executes a SQL file query and returns rows
func (db *DB) QuerySQLFile(ctx context.Context, filePath string, args ...interface{}) (pgx.Rows, error) {
	sql, err := LoadSQLFile(filePath)
	if err != nil {
		return nil, err
	}

	rows, err := db.Pool.Query(ctx, sql, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to query SQL file %s: %w", filePath, err)
	}

	return rows, nil
}

// ExecuteSQLString executes a SQL string with optional parameters
func (db *DB) ExecuteSQLString(ctx context.Context, sql string, args ...interface{}) error {
	_, err := db.Pool.Exec(ctx, sql, args...)
	if err != nil {
		return fmt.Errorf("failed to execute SQL: %w", err)
	}
	return nil
}

// SeedDatabaseOptions holds options for seeding the database
type SeedDatabaseOptions struct {
	Context       context.Context
	Logger        Logger
	MigrationsDir string
}

// SeedDatabase seeds the database with initial data
func (db *DB) SeedDatabase(opts SeedDatabaseOptions) error {
	opts.Logger.Info("Starting database seeding")

	// Look for seed files in the migrations directory
	seedFiles := []string{
		filepath.Join(opts.MigrationsDir, "001_schema.sql"),
		filepath.Join(opts.MigrationsDir, "002_seed_data.sql"),
	}

	for _, seedFile := range seedFiles {
		if _, err := os.Stat(seedFile); os.IsNotExist(err) {
			opts.Logger.Info("Seed file not found, skipping", zap.String("file", seedFile))
			continue
		}

		opts.Logger.Info("Executing seed file", zap.String("file", seedFile))
		if err := db.ExecuteSQLFile(opts.Context, seedFile); err != nil {
			return fmt.Errorf("failed to execute seed file %s: %w", seedFile, err)
		}
	}

	opts.Logger.Info("Database seeding completed")
	return nil
}

// ReplaceSQLParams replaces named parameters in SQL with positional parameters
// Example: "SELECT * FROM users WHERE id = :id" -> "SELECT * FROM users WHERE id = $1"
func ReplaceSQLParams(sql string, params map[string]interface{}) (string, []interface{}) {
	args := make([]interface{}, 0, len(params))
	argIndex := 1

	for key, value := range params {
		placeholder := fmt.Sprintf("$%d", argIndex)
		sql = strings.ReplaceAll(sql, ":"+key, placeholder)
		args = append(args, value)
		argIndex++
	}

	return sql, args
}
