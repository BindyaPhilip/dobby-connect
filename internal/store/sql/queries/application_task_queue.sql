-- name: CreateApplicationTaskQueue :one
INSERT INTO application_task_queue (application_id,
                                    type,
                                    approval_level,
                                    to_user_id,
                                    from_user_id,
                                    status, updated_at, created_at)
VALUES ($1, $2, $3, $4, $5, $6, now(), now())
RETURNING *;

-- name: FindApplicationTaskQueueByUserTypeAndStatus :one
SELECT atq.*
FROM application_task_queue atq
JOIN applications a ON atq.application_id = a.id
WHERE atq.to_user_id = $1
  AND atq.status = $2
  AND atq.type = $3 AND a.type = $4 ORDER BY atq.created_at;

-- name: FindApplicationTaskQueueByID :one
SELECT *
FROM application_task_queue
WHERE id = $1;

-- name: ExistsApplicationTaskQueueByTaskID :one
    SELECT EXISTS(SELECT 1 FROM application_task_queue WHERE id = $1 AND status = $2);

-- name: ListApplicationTaskQueueByTrackingNumber :many
SELECT atq.*
FROM application_task_queue atq
JOIN applications a ON atq.application_id = a.id
WHERE a.tracking_number = $1;

-- name: ExistsUnApprovedTasksForApplication :one
SELECT EXISTS(
    SELECT 1
    FROM application_task_queue
    WHERE application_id = $1
      AND status != 'APPROVED'
) AS has_unapproved_tasks;

-- name: GetUserAssignedApplicationById :one
SELECT *
FROM application_task_queue
WHERE application_id = $1
  AND type = $2
  AND to_user_id = $3
  AND status = 'ASSIGNED'
ORDER BY created_at DESC
LIMIT 1;

-- name: UpdateTaskAndRelease :exec
UPDATE application_task_queue
SET status     = $2,
    updated_at = now()
WHERE id = $1;

-- name: ListTaskQueue :one
SELECT pa.*, a.tracking_number
FROM application_task_queue pa
         JOIN applications a ON pa.application_id = a.id
ORDER BY pa.created_at DESC;

-- name: FindQueriedTasksForApplication :many
SELECT * FROM application_task_queue WHERE status = 'QUERIED' AND application_id = $1;