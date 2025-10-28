-- name: CreateNatureOfBusiness :one
INSERT INTO nature_of_businesses (name)
VALUES ($1)
RETURNING *;

-- name: UpdateNatureOfBusiness :one
UPDATE nature_of_businesses
SET name = $2, status = $3
WHERE id = $1
RETURNING *;

-- name: ListNatureOfBusinesses :many
SELECT
    id,
    name,
    status,
    created_at,
    updated_at
FROM nature_of_businesses
ORDER BY name;

-- name: GetNatureOfBusinessById :one
SELECT
    id,
    name,
    status,
    created_at,
    updated_at
FROM nature_of_businesses
WHERE id = $1
LIMIT 1;

-- name: DeleteNatureOfBusinessById :exec
DELETE FROM nature_of_businesses where id = $1;
