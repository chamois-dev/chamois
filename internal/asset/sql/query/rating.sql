-- name: RatingExists :one
SELECT
    EXISTS (
        SELECT
            1
        FROM
            rating
        WHERE
            name = ?);

-- name: AllRatings :many
SELECT
    *
FROM
    rating;
