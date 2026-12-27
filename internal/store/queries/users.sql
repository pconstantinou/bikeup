-- name: CreateUser :one
INSERT INTO users (email, password_hash, google_sub)
VALUES ($1, $2, $3)
RETURNING id, email, password_hash, google_sub, created_at;

-- name: GetUserByEmail :one
SELECT id, email, password_hash, google_sub, created_at
FROM users
WHERE email = $1;

-- name: GetUserByGoogleSub :one
SELECT id, email, password_hash, google_sub, created_at
FROM users
WHERE google_sub = $1;

-- name: GetUserByID :one
SELECT id, email, password_hash, google_sub, created_at
FROM users
WHERE id = $1;

-- name: AttachGoogleSub :execrows
UPDATE users
SET google_sub = $2, updated_at = now()
WHERE id = $1;
