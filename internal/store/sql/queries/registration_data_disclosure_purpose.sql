-- name: CreateDataDisclosurePurpose :one
INSERT INTO data_disclosure_purpose (name, status)
VALUES ($1, $2)
RETURNING *;

-- name: UpdateDataDisclosurePurpose :one
UPDATE data_disclosure_purpose
SET status = $2,name = $3, updated_at = NOW()
WHERE id = $1
RETURNING *;


-- name: ExistsDataDisclosurePurposeById :one
SELECT EXISTS(SELECT 1 FROM data_disclosure_purpose WHERE id = $1 AND status = 'ACTIVE');

-- name: GetDataDisclosurePurpose :one
SELECT * FROM data_disclosure_purpose
WHERE id = $1;

-- name: GetActiveDataDisclosurePurposes :many
SELECT * FROM data_disclosure_purpose
WHERE status = 'ACTIVE'
ORDER BY created_at DESC;

-- name: ListDataDisclosurePurposes :many
SELECT * FROM data_disclosure_purpose
ORDER BY created_at DESC;

-- name: UpdateDataDisclosurePurposeStatus :one
UPDATE data_disclosure_purpose
SET status = $2, updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeactivateDataDisclosurePurpose :one
UPDATE data_disclosure_purpose
SET status = 'INACTIVE', updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: DeleteDataDisclosurePurpose :exec
DELETE FROM data_disclosure_purpose
WHERE id = $1;

-- name: ListDataDisclosurePurposesByStatus :many
SELECT * FROM data_disclosure_purpose
WHERE status = $1
ORDER BY created_at DESC;