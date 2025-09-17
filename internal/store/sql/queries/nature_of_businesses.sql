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
