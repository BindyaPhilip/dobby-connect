-- name: CreateRegulator :one
INSERT INTO regulators (name, status)
VALUES ($1, COALESCE($2, 'ACTIVE'))
RETURNING *;

-- name: UpdateRegulator :one
UPDATE regulators
SET name = $2,
    status = COALESCE($3, 'ACTIVE')
WHERE id = $1
RETURNING *;


-- name: ListRegulators :many
SELECT id,
       name,
       status,
       created_at,
       updated_at
FROM regulators
ORDER BY name;


-- name: GetRegulatorById :one
SELECT id,
       name,
       status,
       created_at,
       updated_at
FROM regulators
WHERE id = $1
LIMIT 1;

-- name: DeleteRegulatorById :exec
DELETE FROM regulators WHERE id = $1;
