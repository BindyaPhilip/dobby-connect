-- name: CreateClassification :one
INSERT INTO classifications (id, description, code, parent_id)
VALUES ($1, $2, $3)
RETURNING *;


-- name: UpdateClassification :one
UPDATE classifications
SET description        = $2,
    code = $3,
    status = COALESCE($4, 'ACTIVE'),
    parent_id   = $5
WHERE id = $1
RETURNING *;

-- name: ListClassifications :many
SELECT *
FROM classifications
WHERE (
    -- when has_parent_id = false → parent_id IS NULL
    (NOT @has_parent_id AND parent_id IS NULL)
        -- when has_parent_id = true → parent_id = @parent_id
        OR (@has_parent_id AND parent_id = @parent_id)
    )
  AND (
    (NOT @has_status) OR status = @status
    )
ORDER BY description;

-- name: GetClassificationById :one
SELECT *
FROM classifications
WHERE id = $1
LIMIT 1;

-- name: DeleteClassificationById :exec
DELETE
FROM classifications
WHERE id = $1;