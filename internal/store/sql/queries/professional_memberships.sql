-- name: CreateProfessionalMembership :one
INSERT INTO professional_memberships (
    name,
    description,
    status
) VALUES (
             $1, $2, COALESCE($3, 'ACTIVE')
         )
RETURNING *;


-- name: UpdateProfessionalMembership :one
UPDATE professional_memberships
SET
    name = $2,
    description = $3,
    status = $4,
    updated_at = now()
WHERE id = $1
RETURNING *;

-- name: GetProfessionalMembershipById :one
SELECT
    id,
    name,
    description,
    status,
    created_at,
    updated_at
FROM professional_memberships
WHERE id = $1;

-- name: ListProfessionalMemberships :many
SELECT
    id,
    name,
    description,
    status,
    created_at,
    updated_at
FROM professional_memberships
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

-- name: DeleteProfessionalMembershipById :exec
DELETE FROM professional_memberships WHERE id = $1;