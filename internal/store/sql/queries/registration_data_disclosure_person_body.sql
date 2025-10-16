-- name: CreateDataDisclosurePersonBody :one
INSERT INTO data_disclosure_person_body (name, status)
VALUES ($1, $2)
RETURNING *;

-- name: GetDataDisclosurePersonBody :one
SELECT *
FROM data_disclosure_person_body
WHERE id = $1;

-- name: ExistsDataDisclosurePersonBodyById :one
SELECT EXISTS(SELECT 1 FROM data_disclosure_person_body WHERE id = $1 AND status = 'ACTIVE');

-- name: GetActiveDataDisclosurePersonBodies :many
SELECT *
FROM data_disclosure_person_body
WHERE status = 'ACTIVE'
ORDER BY created_at DESC;

-- name: ListDataDisclosurePersonBodies :many
SELECT *
FROM data_disclosure_person_body
ORDER BY created_at DESC;

-- name: UpdateDataDisclosurePersonBody :one
UPDATE data_disclosure_person_body
SET status     = $2,
    name=$3,
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeactivateDataDisclosurePersonBody :one
UPDATE data_disclosure_person_body
SET status     = 'INACTIVE',
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeleteDataDisclosurePersonBody :exec
DELETE
FROM data_disclosure_person_body
WHERE id = $1;

-- name: ListDataDisclosurePersonBodiesByStatus :many
SELECT *
FROM data_disclosure_person_body
WHERE status = $1
ORDER BY created_at DESC;