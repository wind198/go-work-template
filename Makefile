.PHONY: help run-dev run-prod build clean install-air

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-15s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

install-air: ## Install air for hot reload
	@echo "Installing air..."
	@go install github.com/cosmtrek/air@latest
	@echo "Air installed successfully!"

run-dev: ## Run user-service in development mode with air
	@echo "Starting user-service in development mode..."
	@cd services/user-service && ENVIRONMENT=development PORT=8080 air

run-prod: ## Run user-service in production mode with air
	@echo "Starting user-service in production mode..."
	@cd services/user-service && ENVIRONMENT=production PORT=8080 air

build: ## Build all services
	@echo "Building services..."
	@cd services/user-service && go build -o ../../tmp/user-service .

clean: ## Clean build artifacts
	@echo "Cleaning build artifacts..."
	@rm -rf tmp/
	@find . -name "*.test" -delete
	@find . -name "build-errors.log" -delete

test: ## Run tests
	@echo "Running tests..."
	@go test ./...

sqlc-generate: ## Generate sqlc code for user-service
	@echo "Generating sqlc code..."
	@cd services/user-service && make sqlc-generate
