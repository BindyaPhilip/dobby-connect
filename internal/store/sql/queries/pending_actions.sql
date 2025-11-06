-- name: CreatePendingActions :one
INSERT INTO pending_actions (application_id, approval_level, user_type)
VALUES ($1, $2, $3)
RETURNING
    *;

-- name: CreatePendingActionsBatch :batchmany
INSERT INTO pending_actions (application_id, approval_level, user_type)
VALUES ($1, $2, $3)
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
SELECT *
FROM pending_actions
WHERE approval_level = $1
  AND user_type = $2
ORDER BY created_at
LIMIT 1;