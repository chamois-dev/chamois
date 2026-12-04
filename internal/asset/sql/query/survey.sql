-- name: GetRecordByID :one
SELECT
    *
FROM
    survey
WHERE
    id = ?;

-- name: CreateSurvey :exec
INSERT INTO survey (rating)
    VALUES (?);
