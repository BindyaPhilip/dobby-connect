-- name: CreateProfessionalQualification :one
INSERT INTO professional_qualifications (
    name,
    description,
    status
) VALUES (
             $1, $2, $3
         )
RETURNING
    id,
    name,
    description,
    status,
    created_at,
    updated_at;

-- name: UpdateProfessionalQualification :one
UPDATE professional_qualifications
SET
    name = $2,
    description = $3,
    status = $4,
    updated_at = NOW()
WHERE id = $1
RETURNING
    id,
    name,
    description,
    status,
    created_at,
    updated_at;


-- name: ListProfessionalQualifications :many
SELECT
    id,
    name,
    description,
    status,
    created_at,
    updated_at
FROM professional_qualifications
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

-- name: GetProfessionalQualificationById :one
SELECT
    id,
    name,
    description,
    status,
    created_at,
    updated_at
FROM professional_qualifications
WHERE id = $1;