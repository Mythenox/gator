-- name: GetOneUser :one
SELECT *
FROM users
WHERE name = $1;
