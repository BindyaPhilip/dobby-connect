-- name: CreatePendingActions :one
INSERT INTO pending_actions (application_id, approval_level, user_type)
VALUES ($1, $2, $3)
ON CONFLICT (application_id, approval_level, user_type) DO NOTHING
RETURNING
    *;

-- name: CreatePendingActionsBatch :batchmany
INSERT INTO pending_actions (application_id, approval_level, user_type)
VALUES ($1, $2, $3)
ON CONFLICT (application_id, approval_level, user_type) DO NOTHING
RETURNING
    *;

-- name: GetPendingActionsByApplicationID :one
SELECT *
FROM pending_actions
WHERE application_id = $1;

-- name: DeletePendingActionsById :exec
DELETE
FROM pending_actions
WHERE id = $1;

-- name: GetEarliestPendingActions :one
SELECT p.*
FROM pending_actions p
         JOIN applications a ON p.application_id = a.id
WHERE p.approval_level = $1
  AND p.user_type = $2
  AND a.type = $3
ORDER BY p.created_at
LIMIT 1;

-- name: ExistsPendingActionsForApplication :one
SELECT EXISTS(SELECT 1
              FROM pending_actions
              WHERE application_id = $1) AS exists;


-- name: ListPendingActions :one
SELECT pa.*, a.tracking_number
FROM pending_actions pa
         JOIN applications a ON pa.application_id = a.id
ORDER BY pa.created_at DESC;
