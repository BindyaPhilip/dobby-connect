-- name: CreateDisclosureBody :one
INSERT INTO disclosure_bodies (name, status)
VALUES ($1, $2)
RETURNING *;

-- name: GetDisclosureBody :one
SELECT *
FROM disclosure_bodies
WHERE id = $1;

-- name: ExistsDisclosureBodyById :one
SELECT EXISTS(SELECT 1 FROM disclosure_bodies WHERE id = $1);

-- name: GetActiveDisclosureBodies :many
SELECT *
FROM disclosure_bodies
ORDER BY name;

-- name: ListDisclosureBodies :many
SELECT *
FROM disclosure_bodies
ORDER BY created_at DESC;

-- name: UpdateDisclosureBody :one
UPDATE disclosure_bodies
SET status     = $2,
    name=$3,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeactivateDisclosureBody :one
UPDATE disclosure_bodies
SET status     = 'INACTIVE',
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeleteDisclosureBody :exec
DELETE
FROM disclosure_bodies
WHERE id = $1;

-- name: ListDisclosureBodiesByStatus :many
SELECT *
FROM disclosure_bodies
WHERE status = $1
ORDER BY created_at DESC;