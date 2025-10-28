-- name: CreateLawForDataCollection :one
INSERT INTO laws_for_data_collection (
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

-- name: GetLawForDataCollectionById :one
SELECT
    id,
    name,
    description,
    status,
    created_at,
    updated_at
FROM laws_for_data_collection
WHERE id = $1;

-- name: ListLawForDataCollection :many
SELECT
    id,
    name,
    description,
    status,
    created_at,
    updated_at
FROM laws_for_data_collection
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

-- name: DeleteLawForDataCollectionById :exec
DELETE FROM laws_for_data_collection WHERE id = $1;

-- name: UpdateLawForDataCollectionById :one
UPDATE laws_for_data_collection
SET
    name = $2,
    description = $3,
    status = $4,
    updated_at = NOW()
WHERE id = $1
returning *;