-- name: CreateSession :one
INSERT INTO session (id, user_id, expires_at)
    VALUES (?, ?, ?)
RETURNING
    *;
