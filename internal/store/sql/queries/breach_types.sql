-- name: CreateBreachType :one
INSERT INTO breach_types (
    name,
    description,
    status
) VALUES (
             UPPER($1),
             $2,
             COALESCE($3, 'ACTIVE')
         )
ON CONFLICT (name) DO UPDATE
    SET description = EXCLUDED.description,
        status      = COALESCE(EXCLUDED.status, 'ACTIVE')
RETURNING *;

-- name: GetBreachTypeById :one
SELECT
    id,
    name,
    description,
    status,
    created_at,
    updated_at
FROM breach_types
WHERE id = $1;

-- name: ListBreachTypes :many
SELECT
    id,
    name,
    description,
    status,
    created_at,
    updated_at
FROM breach_types
WHERE (
    $1::text = '' OR
    CONCAT(
            name, ' ',
            COALESCE(description, ''), ' ',
            status
    ) ILIKE '%' || $1::text || '%'
    )
  AND (
    $2::text = '' OR
    status = $2::text
    )
ORDER BY created_at DESC;

-- name: DeleteBreachTypeById :exec
DELETE FROM breach_types WHERE id = $1;

-- name: UpdateBreachTypeById :one
UPDATE breach_types
SET
    name = $2,
    description = $3,
    status = $4,
    updated_at = NOW()
WHERE id = $1
returning *;