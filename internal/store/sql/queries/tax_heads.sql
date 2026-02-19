-- name: UpsertTaxHead :one
INSERT INTO tax_heads (name,
                       code,
                       description,
                       status)
VALUES ($1,
        $2,
        $3,
        COALESCE($4, 'ACTIVE'))
ON CONFLICT (code) DO UPDATE
    SET description = EXCLUDED.description,
        code        = EXCLUDED.code,
        status      = COALESCE(EXCLUDED.status, 'ACTIVE'),
        updated_at  = NOW()
RETURNING *;

-- name: UpsertApplicationTaxHead :one
INSERT INTO application_tax_heads (tax_head_id, application_type)
VALUES ($1, $2)
ON CONFLICT (application_type)
    DO UPDATE SET tax_head_id = EXCLUDED.tax_head_id,
                  updated_at  = now()
RETURNING *;

-- name: GetApplicationTaxHeadByApplicationType :one
SELECT ath.*, th.name as tax_head_name, th.code as tax_head_code
from application_tax_heads ath
         JOIN tax_heads th ON ath.tax_head_id = th.id
where ath.application_type = $1;

-- name: GetTaxHeadById :one
SELECT *
FROM tax_heads
WHERE id = $1;

-- name: ListTaxHeads :many
SELECT *
FROM tax_heads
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
ORDER BY name;

-- name: DeleteTaxHeadById :exec
DELETE
FROM tax_heads
WHERE id = $1;