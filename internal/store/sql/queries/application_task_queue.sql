-- name: CreateApplicationTaskQueue :one
INSERT INTO application_task_queue (
    application_id,
    type,
    to_user_id,
    from_user_id,
    status
) VALUES (
             $1, $2, $3, $4, $5
         )
RETURNING id, application_id, type, to_user_id, from_user_id, status, created_at, updated_at;

-- name: GetApplicationTaskQueueByUserTypeAndStatus :one
SELECT * FROM application_task_queue WHERE to_user_id = $1 AND status = $2 AND type = $3;

-- name: UpdateTaskAndRelease :exec
UPDATE application_task_queue
SET status = $2, updated_at = now()
WHERE id = $1
RETURNING id;