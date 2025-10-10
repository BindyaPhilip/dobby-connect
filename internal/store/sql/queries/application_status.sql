-- name: CreateApplicationStatus :one
INSERT INTO application_statuses (application_id,
                                  type,
                                  user_id,
                                  data,
                                  status,
                                  description)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: ListApplicationStatusByIDAndStatus :many
SELECT *
FROM application_statuses
WHERE application_id = $1::uuid AND status = $2::text
ORDER BY created_at DESC;

-- name: GetUserAssignedApplicationById :one
SELECT *
FROM application_task_queue
WHERE application_id = $1
  AND type = $2
  AND to_user_id = $3
  AND status = 'ASSIGNED'
ORDER BY created_at DESC
LIMIT 1;

-- name: GetLastEntryByApplicationId :one
SELECT *
FROM application_statuses
WHERE application_id = $1
ORDER BY created_at DESC
LIMIT 1;

-- name: ExistsByApplicationIdTypeAndStatus :one
SELECT EXISTS(SELECT 1 FROM application_statuses WHERE application_id = @application_id AND "type" = @user_type AND status = @status);