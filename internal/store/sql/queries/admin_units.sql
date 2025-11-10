-- name: CreateAdminUnit :one
INSERT INTO admin_units (
    id,
    name,
    type,
    data
) VALUES (
             $1, $2, $3,$4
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

-- name: ExistsAdminUnitById :one
SELECT EXISTS(SELECT 1 FROM admin_units WHERE id = $1);