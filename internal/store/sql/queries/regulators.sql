-- name: CreateRegulator :one
INSERT INTO regulators (name, status)
VALUES ($1, COALESCE($2, 'ACTIVE'))
RETURNING *;

-- name: UpdateRegulator :one
UPDATE regulators
SET name   = $2,
    status = COALESCE($3, 'ACTIVE')
WHERE id = $1
RETURNING *;

-- name: CreateClassificationRegulator :one
INSERT INTO classification_regulators (classification_id, regulator_id)
VALUES ($1, $2)
RETURNING *;

-- name: UpdateClassificationRegulator :one
UPDATE classification_regulators
SET classification_id   = $2,
    regulator_id = $3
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

-- name: ListClassificationRegulators :many
SELECT cr.*,
       r.name as regulator_name,
       c.description as classification_name
FROM classification_regulators cr
         JOIN regulators r on cr.regulator_id = r.id
         JOIN classifications c on cr.classification_id = c.id
WHERE (NOT COALESCE(@has_classification_id::boolean, false)
    OR classification_id = @classification_id
          )
ORDER BY r.name;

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
DELETE
FROM regulators
WHERE id = $1;
