-- name: GetUserByID :one
SELECT * FROM users WHERE id = $1;

-- name: GetUserByUsername :one
SELECT * FROM users WHERE username = $1;

-- name: GetUsersByBalance :many
SELECT * FROM users ORDER BY balance DESC LIMIT $1;

-- name: CreateUser :exec
INSERT INTO users (id, username, email, balance, level, experience, referrer_id, tasks_completed)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8);

-- name: UpdateUser :exec
UPDATE users
SET username = $2, email = $3, balance = $4, level = $5, experience = $6,
    referrer_id = $7, tasks_completed = $8, last_active = NOW(), updated_at = NOW()
WHERE id = $1;

-- name: UserExists :one
SELECT EXISTS(SELECT 1 FROM users WHERE id = $1);

-- name: UsernameExists :one
SELECT EXISTS(SELECT 1 FROM users WHERE username = $1);