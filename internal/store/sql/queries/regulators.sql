-- name: ListRegulators :many
SELECT
    id,
    name,
    status,
    created_at,
    updated_at
FROM regulators
ORDER BY name;


-- name: GetRegulatorById :one
SELECT
    id,
    name,
    status,
    created_at,
    updated_at
FROM regulators
WHERE id = $1
LIMIT 1;
