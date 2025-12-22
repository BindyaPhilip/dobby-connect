-- name: CreateDpiaRisk :one
INSERT INTO dpia_risks (
    name,
    description,
                        position,
    status
) VALUES (
             UPPER($1),
             $2,
          $3,
             COALESCE($4, 'ACTIVE')
         )
ON CONFLICT (name) DO UPDATE
    SET description = EXCLUDED.description,
        status      = COALESCE(EXCLUDED.status, 'ACTIVE')
RETURNING *;

-- name: GetDpiaRiskById :one
SELECT
    id,
    name,
    description,
    status,
    created_at,
    updated_at
FROM dpia_risks
WHERE id = $1;

-- name: ListDpiaRisks :many
SELECT
    id,
    name,
    description,
    status,
    created_at,
    updated_at
FROM dpia_risks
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
ORDER BY position;

-- name: DeleteDpiaRiskById :exec
DELETE FROM dpia_risks WHERE id = $1;

-- name: UpdateDpiaRiskById :one
UPDATE dpia_risks
SET
    name = $2,
    description = $3,
    status = $4,
    updated_at = NOW()
WHERE id = $1
returning *;