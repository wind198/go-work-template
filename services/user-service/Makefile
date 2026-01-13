.PHONY: sqlc sqlc-generate sqlc-validate

# Install sqlc (if not already installed)
sqlc-install:
	@echo "Installing sqlc..."
	@go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest

# Generate code from SQL files
sqlc-generate: sqlc-install
	@echo "Generating code from SQL files..."
	@sqlc generate

# Validate SQL files
sqlc-validate: sqlc-install
	@echo "Validating SQL files..."
	@sqlc vet

# Run both validate and generate
sqlc: sqlc-validate sqlc-generate
