package config

import (
	"fmt"
	"slices"
	"strings"

	"github.com/yourorg/shared/config"
)

// Config holds the service-specific configuration
type Config struct {
	Port        string
	Environment string
	DatabaseURL string
}

// Load loads and validates the service configuration
// It uses the shared config package to load .env files and get environment variables
func Load() *Config {
	// Load environment variables from .env files
	config.LoadEnv()

	// Collect service-specific environment variables with sensible defaults
	cfg := &Config{
		Port:        config.GetEnv("PORT", "8080"),
		Environment: config.GetEnv("ENVIRONMENT", "development"),
		DatabaseURL: config.GetEnv("DATABASE_URL", "postgres://postgres:postgres@localhost:5432/userdb?sslmode=disable"),
	}

	// Validate configuration
	if err := cfg.Validate(); err != nil {
		panic(fmt.Sprintf("invalid configuration: %v", err))
	}

	return cfg
}

// Validate validates the configuration values
func (c *Config) Validate() error {
	// Validate port
	if c.Port == "" {
		return fmt.Errorf("PORT cannot be empty")
	}

	// Validate database URL
	if c.DatabaseURL == "" {
		return fmt.Errorf("DATABASE_URL cannot be empty")
	}

	// Validate environment
	validEnvironments := []string{"development", "dev", "production", "prod", "staging", "test"}
	envLower := strings.ToLower(c.Environment)
	if !slices.Contains(validEnvironments, envLower) {
		return fmt.Errorf("ENVIRONMENT must be one of: %v", validEnvironments)
	}

	return nil
}

// IsDevelopment returns true if the environment is development
func (c *Config) IsDevelopment() bool {
	envLower := strings.ToLower(c.Environment)
	return envLower == "development" || envLower == "dev"
}

// IsProduction returns true if the environment is production
func (c *Config) IsProduction() bool {
	envLower := strings.ToLower(c.Environment)
	return envLower == "production" || envLower == "prod"
}
