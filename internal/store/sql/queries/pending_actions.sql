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

-- name: GetPendingActionByID :one
SELECT *
FROM pending_actions
WHERE id = $1;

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


-- name: ListPendingActions :many
SELECT pa.*,a.status as application_status, a.tracking_number
FROM pending_actions pa
         JOIN applications a ON pa.application_id = a.id
WHERE (NOT COALESCE(@has_search::boolean, false)
    OR a.tracking_number ILIKE '%' || @search::text || '%'
    )
  AND (
    (NOT COALESCE(@has_status::boolean, false)
        OR (
         a.status = @status
         ))
    )
  AND (
    (NOT COALESCE(@has_application_type::boolean, false)
        OR (
         a.type = @application_type
         ))
    )
  AND (
    (NOT COALESCE(@has_user_type::boolean, false)
        OR (
         pa.user_type = @user_type
         ))
    )
  AND (@start_date::timestamp = '0001-01-01 00:00:00' OR a.created_at >= @start_date::timestamp)
  AND (@end_date::timestamp = '0001-01-01 00:00:00' OR a.created_at <= @end_date::timestamp)
ORDER BY a.created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountPendingActions :one
SELECT COUNT(*) AS total
FROM pending_actions pa
         JOIN applications a ON pa.application_id = a.id

WHERE (NOT COALESCE(@has_search::boolean, false)
    OR a.tracking_number ILIKE '%' || @search::text || '%'
    )
  AND (
    (NOT COALESCE(@has_status::boolean, false)
        OR (
         a.status = @status
         ))
    )
  AND (
    (NOT COALESCE(@has_application_type::boolean, false)
        OR (
         a.type = @application_type
         ))
    )
  AND (
    (NOT COALESCE(@has_user_type::boolean, false)
        OR (
         pa.user_type = @user_type
         ))
    )
  AND (@start_date::timestamp = '0001-01-01 00:00:00' OR a.created_at >= @start_date::timestamp)
  AND (@end_date::timestamp = '0001-01-01 00:00:00' OR a.created_at <= @end_date::timestamp);