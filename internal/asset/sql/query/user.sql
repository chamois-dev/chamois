-- name: GetUserByUsername :one
SELECT
    *
FROM
    user
WHERE
    username = ?;

-- name: CreateUser :exec
INSERT INTO user (username, password)
    VALUES (?, ?);
