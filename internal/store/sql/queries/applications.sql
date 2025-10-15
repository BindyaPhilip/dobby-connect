-- name: CreateApplication :one
INSERT INTO applications (tracking_number,
                          type,
                          status,user_id)
VALUES (generate_tracking_number($1), $2, $3, $4)
RETURNING
    *;

-- name: GetApplicationByTrackingNumber :one
SELECT id,
       tracking_number,
       type,
       status,
       user_id,
       created_at,
       updated_at
FROM applications
WHERE tracking_number = $1;

-- name: UpdateApplicationStatus :one
UPDATE applications
SET status     = $2,
    updated_at = NOW()
WHERE id = $1
RETURNING
    *;