-- name: CreateApplicationTaskQueue :one
INSERT INTO application_task_queue (application_id,
                                    type,
                                    approval_level,
                                    to_user_id,
                                    from_user_id,
                                    status,
                                    is_manual,
                                    updated_at,
                                    created_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, now(), now())
RETURNING *;

-- name: FindApplicationTaskQueueByUserTypeAndStatus :one
SELECT atq.*
FROM application_task_queue atq
         JOIN applications a ON atq.application_id = a.id
WHERE atq.to_user_id = $1
  AND atq.status = $2
  AND atq.type = $3
  AND a.type = $4
ORDER BY atq.is_manual DESC, atq.created_at ASC;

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

-- name: CountTasksApprovedAtLevel :one
SELECT COUNT(DISTINCT (type))
FROM application_task_queue
WHERE application_id = $1
  AND approval_level = $2
  AND status = 'APPROVED';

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

-- name: UpdateApplicationTask :exec
UPDATE application_task_queue
SET from_user_id     = $2,
    to_user_id = $3,
    updated_at = now()
WHERE id = $1;

-- name: FindQueriedTasksForApplication :many
SELECT *
FROM application_task_queue
WHERE status = 'QUERIED'
  AND application_id = $1
  AND created_at > $2;


-- name: ListTasks :many
SELECT atq.*,
       a.status as application_status,
       tc.name as to_user,
       fc.name as from_user,
       a.tracking_number
FROM application_task_queue atq
         JOIN applications a ON atq.application_id = a.id
         JOIN auth.user_profiles tc ON tc.user_id = atq.to_user_id
         LEFT JOIN auth.user_profiles fc ON fc.user_id = atq.to_user_id
WHERE (NOT COALESCE(@has_search::boolean, false)
    OR a.tracking_number ILIKE '%' || @search::text || '%'
    )
  AND (
    (NOT COALESCE(@has_status::boolean, false)
        OR (
         atq.status = @status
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
         atq.type = NULLIF(@user_type::text, '')::application_task_queue_type
         ))
    )

  AND (@start_date::timestamp = '0001-01-01 00:00:00' OR a.created_at >= @start_date::timestamp)
  AND (@end_date::timestamp = '0001-01-01 00:00:00' OR a.created_at <= @end_date::timestamp)
ORDER BY a.created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountTasks :one
SELECT COUNT(*) AS total
FROM application_task_queue atq
         JOIN applications a ON atq.application_id = a.id
WHERE (NOT COALESCE(@has_search::boolean, false)
    OR a.tracking_number ILIKE '%' || @search::text || '%'
    )
  AND (
    (NOT COALESCE(@has_status::boolean, false)
        OR (
         atq.status = @status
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
         atq.type = NULLIF(@user_type::text, '')::application_task_queue_type
         ))
    )

  AND (@start_date::timestamp = '0001-01-01 00:00:00' OR a.created_at >= @start_date::timestamp)
  AND (@end_date::timestamp = '0001-01-01 00:00:00' OR a.created_at <= @end_date::timestamp);