-- name: CreateSession :one
INSERT INTO session (id, user_id, expires_at)
    VALUES (?, ?, ?)
RETURNING
    *;

-- name: GetSessionByID :one
SELECT
    *
FROM
    session
WHERE
    id = ?;

-- name: DeleteSessionByID :exec
DELETE FROM session
WHERE id = ?;
