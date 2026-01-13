# SQL Files

This directory contains SQL files for database operations.

## Structure

- `migrations/` - Database schema and seed data
  - `001_schema.sql` - Creates tables and indexes
  - `002_seed_data.sql` - Seeds initial data

- `queries/` - Reusable SQL queries
  - `get_all_users.sql` - Get all users
  - `get_user_by_id.sql` - Get user by ID (uses $1 parameter)
  - `create_user.sql` - Create a new user (uses $1, $2 parameters)

## Using SQL Files with Parameters

SQL files use PostgreSQL's positional parameters (`$1`, `$2`, etc.):

### Example: Query with Parameters

**SQL File** (`sql/queries/get_user_by_id.sql`):
```sql
SELECT id, name, email
FROM users
WHERE id = $1;
```

**Go Code**:
```go
rows, err := db.QuerySQLFile(ctx, "sql/queries/get_user_by_id.sql", userID)
```

### Example: Execute with Multiple Parameters

**SQL File** (`sql/queries/create_user.sql`):
```sql
INSERT INTO users (name, email)
VALUES ($1, $2)
RETURNING id, name, email;
```

**Go Code**:
```go
err := db.ExecuteSQLFile(ctx, "sql/queries/create_user.sql", name, email)
```

## Parameter Order

Parameters are passed in order:
- `$1` = first argument
- `$2` = second argument
- `$3` = third argument
- etc.

## Best Practices

1. Keep SQL files in the `sql/queries/` directory
2. Use descriptive file names (e.g., `get_user_by_id.sql`)
3. Add comments in SQL files explaining parameter usage
4. Use `RETURNING` clause for INSERT/UPDATE operations when you need the result
5. Use `ON CONFLICT` for upsert operations
