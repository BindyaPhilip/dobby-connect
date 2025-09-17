-- name: ListClassifications :many
-- Get all classifications, optionally filtered by parent_id
SELECT
    id,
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