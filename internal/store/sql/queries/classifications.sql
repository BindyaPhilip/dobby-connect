-- name: ListClassifications :many
-- Get all classifications, optionally filtered by parent_id
SELECT
    id,
    name,
    status,
    parent_id,
    created_at,
    updated_at
FROM classifications
WHERE ($1::uuid IS NULL OR parent_id = $1)
ORDER BY name;