package config

import (
	"os"
	"strconv"

	"github.com/joho/godotenv"
)

// LoadEnv loads environment variables from .env files
// Tries to load .env from current directory, then from parent directories
// This allows services to have their own .env or use a workspace-level .env
func LoadEnv() {
	// Try to load .env file from current directory first
	// Then try parent directory (workspace root)
	// Ignore errors if files don't exist - allows app to work with just env vars
	godotenv.Load()             // Try current directory
	godotenv.Load("../../.env") // Try workspace root
}

// GetEnv retrieves an environment variable or returns the default value
func GetEnv(key, defaultValue string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return defaultValue
}

// GetEnvRequired retrieves an environment variable and panics if it's not set
// Use this for required configuration that must be present
func GetEnvRequired(key string) string {
	value := os.Getenv(key)
	if value == "" {
		panic("required environment variable " + key + " is not set")
	}
	return value
}

// GetEnvBool retrieves a boolean environment variable
// Returns true for: "true", "1", "yes", "on" (case-insensitive)
// Returns false for: "false", "0", "no", "off" (case-insensitive)
// Returns defaultValue for any other value
func GetEnvBool(key string, defaultValue bool) bool {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}

	switch value {
	case "true", "1", "yes", "on", "TRUE", "YES", "ON":
		return true
	case "false", "0", "no", "off", "FALSE", "NO", "OFF":
		return false
	default:
		return defaultValue
	}
}

// GetEnvInt retrieves an integer environment variable
// Returns defaultValue if the value cannot be parsed as an integer
func GetEnvInt(key string, defaultValue int) int {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}

	result, err := strconv.Atoi(value)
	if err != nil {
		return defaultValue
	}
	return result
}
