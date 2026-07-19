-- name: CreateUser :one
INSERT INTO users (username, email, password_hash)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE email = $1 LIMIT 1;

-- name: GetUserByUsername :one
SELECT * FROM users WHERE username = $1 LIMIT 1;

-- name: GetUserByID :one
SELECT * FROM users WHERE id = $1 LIMIT 1;

-- name: UpdateUserAvatar :one
UPDATE users SET avatar_url = $2, updated_at = NOW() WHERE id = $1 RETURNING *;

-- name: UpdateUser :one
UPDATE users SET username = $2, email=$3, updated_at = NOW() WHERE id = $1 RETURNING *;
