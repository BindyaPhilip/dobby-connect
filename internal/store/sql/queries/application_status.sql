-- name: CreateApplicationStatus :one
INSERT INTO application_statuses (application_id,
                                  type,
                                  user_id,
                                  data,
                                  status,
                                  description)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: ListApplicationStatuses :many
    SELECT * FROM application_statuses;

-- name: ListApplicationStatusByIDAndStatus :many
SELECT *
FROM application_statuses
WHERE application_id = $1 AND status = $2
ORDER BY created_at DESC;

-- name: ListApplicationStatusByTrackingNumber :many
SELECT aps.*
FROM application_statuses aps
JOIN applications a on aps.application_id = a.id
WHERE a.tracking_number = $1
ORDER BY aps.created_at DESC;


-- name: GetLastEntryByApplicationId :one
SELECT *
FROM application_statuses
WHERE application_id = $1
ORDER BY created_at DESC
LIMIT 1;

-- name: ExistsApplicationStatusByTaskID :one
SELECT EXISTS(SELECT 1 FROM application_statuses aps JOIN application_task_queue atq ON aps.application_id = atq.application_id AND atq.type=aps.type WHERE atq.id = @task_id AND aps.status = @status);