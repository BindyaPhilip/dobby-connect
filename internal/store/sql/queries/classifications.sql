-- name: CreateClassification :one
INSERT INTO classifications (code, description, status, parent_id)
VALUES ($1, $2, $3, $4)
RETURNING *;


-- name: UpdateClassification :one
UPDATE classifications
SET code        = $2,
    description = $3,
    status      = $4,
    parent_id   = $5
WHERE id = $1
RETURNING *;

-- name: ListClassifications :many
-- Get all classifications, optionally filtered by parent_id
SELECT *
FROM classifications
WHERE
    parent_id IS NOT DISTINCT FROM @parent_id
ORDER BY description;

-- name: GetClassificationById :one
-- Get a classification by its ID
SELECT *
FROM classifications
WHERE id = $1
LIMIT 1;

-- name: DeleteClassificationById :exec
DELETE FROM classifications WHERE id = $1;