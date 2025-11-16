-- name: RegisterUser :one
INSERT INTO users (username, email, password_hash, api_key)
VALUES ($1, $2, $3, encode(random()::text::bytea, 'hex'))
RETURNING *;

-- name: GetUserByApiKey :one
SELECT * FROM users WHERE api_key = $1;