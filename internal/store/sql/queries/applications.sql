-- name: CreateApplication :one
INSERT INTO applications (tracking_number,
                          type,
                          status,
                          user_id)
VALUES (generate_tracking_number($1), $2, $3, $4)
RETURNING
    *;

-- name: GetApplicationByUserIdStatusAndType :one
SELECT *
FROM applications
WHERE user_id = $1
  AND status = $2
  AND type = $3;

-- name: GetApplicationByTrackingNumber :one
SELECT *
FROM applications
WHERE tracking_number = $1;

-- name: FindApplicationByID :one
SELECT *
FROM applications
WHERE id = $1;

-- name: UpdateApplicationStatus :one
UPDATE applications
SET status     = $2,
    updated_at = NOW()
WHERE id = $1
RETURNING
    *;

-- name: UpdateApplicationRespondedAt :one
UPDATE applications
SET query_responded_at = NOW()
WHERE id = $1
RETURNING *;

-- name: GetApplicationStatistics :many
SELECT type, COUNT(*)
from applications
WHERE status != 'DRAFT'
group by type;

-- name: GetApplicationStatisticsWithStatus :many
SELECT type, status, COUNT(*)
from applications
WHERE status != 'DRAFT'
group by type, status;