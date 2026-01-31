-- name: CreateEducationQualification :one
INSERT INTO education_qualifications (
    name,
    description,
    status
) VALUES (
             $1, $2, $3
         )
RETURNING *;

-- name: UpdateEducationQualification :one
UPDATE education_qualifications
SET
    name = $2,
    description = $3,
    status = $4,
    updated_at = NOW()
WHERE id = $1
RETURNING *;


-- name: ListEducationQualifications :many
SELECT
    id,
    name,
    description,
    status,
    created_at,
    updated_at
FROM education_qualifications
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

-- name: GetEducationQualificationById :one
SELECT
    id,
    name,
    description,
    status,
    created_at,
    updated_at
FROM education_qualifications
WHERE id = $1;

-- name: DeleteEducationQualificationById :exec
DELETE FROM education_qualifications WHERE id = $1;