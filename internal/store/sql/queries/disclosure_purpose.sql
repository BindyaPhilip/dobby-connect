-- name: CreateDisclosurePurpose :one
INSERT INTO disclosure_purposes (name, status)
VALUES ($1, $2)
RETURNING *;

-- name: UpdateDisclosurePurpose :one
UPDATE disclosure_purposes
SET status = $2,name = $3, updated_at = NOW()
WHERE id = $1
RETURNING *;


-- name: ExistsDisclosurePurposeById :one
SELECT EXISTS(SELECT 1 FROM disclosure_purposes WHERE id = $1);

-- name: GetDisclosurePurpose :one
SELECT * FROM disclosure_purposes
WHERE id = $1;

-- name: ListDisclosurePurposes :many
SELECT * FROM disclosure_purposes
ORDER BY name;

-- name: UpdateDisclosurePurposeStatus :one
UPDATE disclosure_purposes
SET status = $2, updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeactivateDisclosurePurpose :one
UPDATE disclosure_purposes
SET status = 'INACTIVE', updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeleteDisclosurePurpose :exec
DELETE FROM disclosure_purposes
WHERE id = $1;

-- name: ListDisclosurePurposesByStatus :many
SELECT * FROM disclosure_purposes
WHERE status = $1
ORDER BY created_at DESC;