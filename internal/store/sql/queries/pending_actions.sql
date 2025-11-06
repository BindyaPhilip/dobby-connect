-- name: CreatePendingActions :one
INSERT INTO pending_actions (application_id, approval_level, user_type)
VALUES ($1, $2, $3)
RETURNING
    *;

-- name: GetPendingActionsByApplicationID :one
SELECT *
FROM pending_actions
WHERE application_id = $1;