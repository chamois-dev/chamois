-- name: CreateMigration :exec
INSERT
    OR IGNORE INTO migration (name)
        VALUES (?);

-- name: GetCompletedMigrations :many
SELECT
    name
FROM
    migration;
