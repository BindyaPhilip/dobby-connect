-- name: CreateTask :one
INSERT INTO application_task_queue
    (application_id, application_task_token, user_id, from_user_id, from_task_id,type, status)
VALUES 
    ($1, $2, $3, $4, $5, $6, $7)
RETURNING id;

-- name: ExistsTaskByApplicationIdTypeAndStatus :one
SELECT EXISTS(SELECT 1 FROM application_task_queue WHERE application_id = $1 AND type = $2 AND status=$3);


-- name: UpdateTaskAndRelease :exec
UPDATE application_task_queue
SET status = $2, application_task_token=NULL, updated_at = now()
WHERE id = $1
RETURNING id;

-- name: GetTaskByIdAndUserId :one
SELECT *
FROM application_task_queue
WHERE id = $1 AND user_id = $2;

-- name: GetTaskById :one
SELECT *
FROM application_task_queue
WHERE id = $1;

-- name: GetTaskByApplicationIdAndType :one
SELECT id
FROM application_task_queue
WHERE application_id = $1 AND type=$2
ORDER BY created_at DESC
LIMIT 1;

-- name: GetLastApplicationTaskId :one
SELECT id
FROM application_task_queue
WHERE application_id = $1
ORDER BY created_at DESC
LIMIT 1;

-- name: GetLastApplicationTask :one
SELECT *
FROM application_task_queue
WHERE application_id = $1
ORDER BY created_at DESC
LIMIT 1;

-- name: IsApplicationAssignedToUser :one
SELECT EXISTS (
    SELECT 1
    FROM application_task_queue
    WHERE application_task_token = $1 AND user_id = $2
);