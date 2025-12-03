-- name: CreateApplicationStatus :one
INSERT INTO application_statuses (application_id,
                                  type,
                                  level,
                                  user_id,
                                  data,
                                  status,
                                  description)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: ListApplicationStatusByIDAndStatus :many
SELECT *
FROM application_statuses
WHERE application_id = $1 AND status = $2
ORDER BY created_at DESC;

-- name: ListApplicationStatusByIDAndStatusSince :many
SELECT *
FROM application_statuses
WHERE application_id = $1 AND status = $2 AND created_at >= $3
ORDER BY created_at DESC;

-- name: ListApplicationStatusByTrackingNumber :many
SELECT aps.*
FROM application_statuses aps
JOIN applications a on a.id =aps.application_id
WHERE a.tracking_number = $1
ORDER BY aps.created_at;


-- name: GetLastEntryByApplicationId :one
SELECT *
FROM application_statuses
WHERE application_id = $1
ORDER BY created_at DESC
LIMIT 1;

-- name: GetLastSubmittedApplicationStatusByApplicationId :one
SELECT *
FROM application_statuses
WHERE application_id = $1
  AND status = 'SUBMITTED'
  AND type = 'USER'
ORDER BY created_at DESC
LIMIT 1;

-- name: ListApplicationStatusApplicationId :many
SELECT * FROM application_statuses aps WHERE aps.application_id = $1::uuid ORDER BY aps.created_at DESC;

-- name: ExistsApplicationStatusByTaskID :one
SELECT EXISTS(SELECT 1 FROM application_statuses aps JOIN application_task_queue atq ON aps.application_id = atq.application_id AND atq.type::text = aps.type::text WHERE atq.id = @task_id AND aps.status = @status);