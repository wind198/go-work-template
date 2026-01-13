-- name: GetUsers :many
SELECT id, name, email
FROM users
ORDER BY id ASC;
