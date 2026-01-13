# SQLC Setup Guide

This project uses [sqlc](https://sqlc.dev/) to generate type-safe Go code from SQL queries. This provides compile-time safety and eliminates runtime SQL errors.

## Why SQLC?

1. **Type Safety**: Compile-time checking of SQL queries
2. **No ORM Overhead**: Direct SQL control with generated Go code
3. **SQL-First**: Write SQL, get Go code automatically
4. **Production-Grade**: Used by companies like Shopify, Twitch, and others
5. **Works with pgx**: Perfect for our PostgreSQL setup

## Installation

```bash
go install github.com/sqlc-dev/sqlc/cmd/sqlc@latest
```

Or use the Makefile:
```bash
make sqlc-install
```

## Usage

### 1. Write SQL with sqlc annotations

In your SQL files, add comments to define the function:

```sql
-- name: GetUsers :many
SELECT id, name, email
FROM users
ORDER BY id ASC;

-- name: GetUserByID :one
SELECT id, name, email
FROM users
WHERE id = $1;

-- name: CreateUser :one
INSERT INTO users (name, email)
VALUES ($1, $2)
RETURNING id, name, email;
```

**Annotations:**
- `:one` - Returns a single row
- `:many` - Returns multiple rows
- `:exec` - Executes without returning rows
- `:execrows` - Executes and returns affected row count

### 2. Generate Go code

```bash
make sqlc-generate
# or
sqlc generate
```

This generates:
- `internal/sqlc_generated/models.go` - Type definitions
- `internal/sqlc_generated/*.sql.go` - Query functions
- `internal/sqlc_generated/db.go` - Database interface

### 3. Use generated code

```go
import "github.com/yourorg/user-service/internal/sqlc_generated"

// Create queries instance
queries := sqlc_generated.New(pool)

// Use type-safe queries
users, err := queries.GetUsers(ctx)
user, err := queries.GetUserByID(ctx, 1)
newUser, err := queries.CreateUser(ctx, db.CreateUserParams{
    Name:  "John",
    Email: "john@example.com",
})
```

## Benefits Over Raw SQL

### Before (Raw SQL):
```go
rows, err := db.QuerySQLFile(ctx, "sql/queries/get_user_by_id.sql", id)
// Manual scanning, no type safety
var userID int
var name, email string
rows.Scan(&userID, &name, &email)
```

### After (SQLC):
```go
user, err := queries.GetUserByID(ctx, int32(id))
// Type-safe, auto-generated struct
// user.ID, user.Name, user.Email
```

## Configuration

See `sqlc.yaml` for configuration:
- `queries`: Directory with SQL query files
- `schema`: Directory with migration files
- `gen.go.out`: Output directory for generated code

## Workflow

1. Write SQL in `sql/queries/*.sql` with sqlc annotations
2. Run `make sqlc-generate` to generate Go code
3. Use generated `db.Queries` in your handlers
4. Enjoy type safety and compile-time checks!

## Example Handler

See `internal/handlers/handlers.go` for an example using sqlc-generated code.

## Migration Path

You can gradually migrate:
1. Keep existing raw SQL handlers
2. Add sqlc for new queries
3. Migrate old queries one by one
4. Both approaches can coexist
