-- name: CreateClassification :one
INSERT INTO classifications (code, description, status, parent_id)
VALUES ($1, $2, $3, $4) RETURNING id,
    description,
    status,
    parent_id,
    created_at,
    updated_at;

-- name: ListClassifications :many
-- Get all classifications, optionally filtered by parent_id
SELECT id,
       description,
       status,
       parent_id,
       created_at,
       updated_at
FROM classifications
WHERE (
          $1::uuid = '00000000-0000-0000-0000-000000000000' -- no filter, get all
              OR parent_id = $1
          )
ORDER BY description;

-- name: GetClassificationById :one
-- Get a classification by its ID
SELECT id,
       description,
       status,
       parent_id,
       created_at,
       updated_at
FROM classifications
WHERE id = $1
LIMIT 1;