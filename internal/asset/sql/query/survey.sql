-- name: GetRecordByID :one
SELECT
    *
FROM
    survey
WHERE
    id = ?;
