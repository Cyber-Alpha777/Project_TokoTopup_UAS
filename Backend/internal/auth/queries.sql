-- name: CreateUser :one
INSERT INTO users (name, email, password_hash, birth_date, whatsapp, role)
VALUES ($1, $2, $3, $4, $5, $6) RETURNING *;

-- name: GetUserByEmail :one
SELECT * FROM users WHERE email = $1;

-- name: GetUserByID :one
SELECT * FROM users WHERE id = $1;

-- name: ListUsersByIDs :many
SELECT * FROM users WHERE id = ANY(sqlc.arg('ids')::bigint[]);