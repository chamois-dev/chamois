-- name: GetSurveyByID :one
SELECT
    *
FROM
    survey
WHERE
    id = ?;

-- name: CreateSurvey :exec
INSERT INTO survey (rating)
    VALUES (?);

-- name: GetSurveysBetween :many
SELECT
    *
FROM
    survey
WHERE
    created_at BETWEEN ? AND ?;
