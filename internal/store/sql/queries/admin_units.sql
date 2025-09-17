-- name: CreateAdminUnit :one
INSERT INTO admin_units (
    name,
    type,
    data
) VALUES (
             $1, $2, $3
         )
RETURNING
    id,
    name,
    type,
    data;

-- name: GetAdminUnitByID :one
SELECT
    id,
    name,
    type,
    data
FROM admin_units
WHERE id = $1;