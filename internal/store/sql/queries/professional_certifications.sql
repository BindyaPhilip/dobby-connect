-- name: CreateProfessionalCertification :one
INSERT INTO professional_certifications (
    name,
    description,
    status
) VALUES (
             $1, $2, COALESCE($3, 'ACTIVE')
         )
RETURNING *;

-- name: UpdateProfessionalCertification :one
UPDATE professional_certifications
SET
    name = $2,
    description = $3,
    status = $4,
    updated_at = now()
WHERE id = $1
RETURNING *;

-- name: GetProfessionalCertificationById :one
SELECT
    id,
    name,
    description,
    status,
    created_at,
    updated_at
FROM professional_certifications
WHERE id = $1;

-- name: ListProfessionalCertifications :many
SELECT
    id,
    name,
    description,
    status,
    created_at,
    updated_at
FROM professional_certifications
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

-- name: DeleteProfessionalCertificationById :exec
DELETE FROM professional_certifications WHERE id = $1;