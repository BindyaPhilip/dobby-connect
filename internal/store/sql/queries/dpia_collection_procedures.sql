-- name: CreateDpiaDataCollectionProcedure :one
INSERT INTO dpia_data_collection_procedures (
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

-- name: GetDpiaDataCollectionProcedureById :one
SELECT
    id,
    name,
    description,
    status,
    created_at,
    updated_at
FROM dpia_data_collection_procedures
WHERE id = $1;

-- name: ListDpiaDataCollectionProcedures :many
SELECT
    id,
    name,
    description,
    status,
    created_at,
    updated_at
FROM dpia_data_collection_procedures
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

-- name: DeleteDpiaDataCollectionProcedureById :exec
DELETE FROM dpia_data_collection_procedures WHERE id = $1;

-- name: UpdateDpiaDataCollectionProcedureById :one
UPDATE dpia_data_collection_procedures
SET
    name = $2,
    description = $3,
    status = $4,
    updated_at = NOW()
WHERE id = $1
returning *;