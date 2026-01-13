# Go Microservices Workspace

A Go workspace template for microservices development with hot reload and structured logging.

## Project Structure

```
.
├── go.work              # Go workspace file
├── .air.toml            # Air configuration for hot reload
├── services/            # Microservices
│   └── user-service/    # Example user service
│       ├── main.go
│       ├── go.mod
│       ├── .air.toml    # Service-specific air config
│       └── internal/
│           ├── config/  # Service-specific configuration (uses shared/config)
│           └── handlers/ # HTTP handlers
└── shared/              # Shared modules
    ├── config/          # Shared config utilities (.env loading, env helpers)
    │   ├── go.mod
    │   └── env.go
    └── logger/          # Shared logger package
        ├── go.mod
        └── logger.go
```

## Setup

### Prerequisites

- Go 1.21 or later
- [Air](https://github.com/cosmtrek/air) for hot reload

### Install Air

```bash
go install github.com/cosmtrek/air@latest
```

Or using curl:

```bash
curl -sSfL https://raw.githubusercontent.com/cosmtrek/air/master/install.sh | sh -s -- -b $(go env GOPATH)/bin
```

## Usage

### Running with Air (Hot Reload)

From the root directory:
```bash
air
```

Or from a specific service directory:
```bash
cd services/user-service
air
```

### Running Directly

```bash
cd services/user-service
go run main.go
```

### Run with VS Code Tasks

VS Code tasks are defined in the `.vscode/tasks.json` file. To run a task, press `Ctrl+Shift+P` and select the task.

### Run with Makefile

The Makefile is defined in the `Makefile` file. To run a task, run `make <task>`.


## Configuration

The project uses a two-tier configuration approach:

1. **Shared Config** (`shared/config`): Provides common utilities for loading `.env` files and reading environment variables
2. **Service Config** (`services/*/internal/config`): Each service defines its own configuration structure with validation and defaults

### Environment Variables

The `shared/config` package automatically loads `.env` files from:
- Current directory (service directory)
- Parent directory
- Workspace root

Environment variables can be set in three ways (in order of precedence):

1. **System environment variables** (highest priority)
2. **`.env` file** (loaded by `shared/config`)
3. **Default values** (lowest priority, set in service config)

### Shared Config Utilities

The `shared/config` package provides:
- `LoadEnv()`: Loads `.env` files from multiple locations
- `GetEnv(key, defaultValue)`: Get string env var with default
- `GetEnvRequired(key)`: Get required env var (panics if missing)
- `GetEnvBool(key, defaultValue)`: Get boolean env var
- `GetEnvInt(key, defaultValue)`: Get integer env var

### Service Configuration

Each service's `internal/config` package:
- Uses `shared/config` to load environment variables
- Defines service-specific configuration struct
- Provides sensible defaults
- Validates configuration values
- Exposes helper methods (e.g., `IsDevelopment()`, `IsProduction()`)

### Configuration Variables (user-service example)

- `PORT`: Server port (default: 8080)
- `ENVIRONMENT`: Environment mode - `development`, `dev`, `production`, `prod`, `staging`, or `test` (default: development)

### Setting Up .env File

1. Copy the example file:
   ```bash
   cd services/user-service
   cp .env.example .env
   ```

2. Edit `.env` with your configuration:
   ```env
   PORT=8080
   ENVIRONMENT=development
   ```

3. The `.env` file is gitignored, so your secrets won't be committed.

### Development Mode

In development mode, logs are human-readable with colors:

**Using .env file:**
```bash
# .env file
ENVIRONMENT=development
PORT=8080
```

**Or using environment variables:**
```bash
export ENVIRONMENT=development
export PORT=8080
air
```

### Production Mode

In production mode, logs are in JSON format:

**Using .env file:**
```bash
# .env file
ENVIRONMENT=production
PORT=8080
```

**Or using environment variables:**
```bash
export ENVIRONMENT=production
export PORT=8080
air
```

## Logging

The project uses [zap](https://github.com/uber-go/zap) for structured logging:

- **Development**: Human-readable console output with colors
- **Production**: JSON output for log aggregation systems

The logger is configured in `shared/logger/logger.go` and can be used across all services.

## Adding New Services

1. Create a new directory under `services/`
2. Initialize a new Go module: `go mod init github.com/yourorg/service-name`
3. Add the service to `go.work`:
   ```
   use (
       ./services/user-service
       ./services/your-new-service
       ./shared/config
       ./shared/logger
   )
   ```
4. Create a config package in `services/your-new-service/internal/config` that uses `shared/config`
4. Create a `.air.toml` in the service directory for service-specific hot reload

## Workspace Management

The `go.work` file manages the workspace. To add a new module:

```bash
go work use ./services/new-service
```

To remove a module:

```bash
go work edit -dropuse ./services/old-service
```
