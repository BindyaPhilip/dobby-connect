-- name: CreateAdminUnit :one
INSERT INTO admin_units (id,
                         name,
                         type,
                         parent_id,
                         data)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetAdminUnitByID :one
SELECT id,
       name,
       type,
       data
FROM admin_units
WHERE id = $1;

-- name: ExistsAdminUnitById :one
SELECT EXISTS(SELECT 1 FROM admin_units WHERE id = $1);

-- name: CreateAdminUnitBatch :batchmany
INSERT INTO admin_units (
    id,
    name,
    type,
    parent_id,
    data
)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (id) DO UPDATE
    SET
        name = EXCLUDED.name,
        type = EXCLUDED.type,
        parent_id = EXCLUDED.parent_id,
        data = EXCLUDED.data
RETURNING *;