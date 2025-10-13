-- name: CreateApplication :one
INSERT INTO applications (tracking_number,
                          type,
                          status)
VALUES (generate_tracking_number($1), $2, $3)
RETURNING
    id,
    tracking_number,
    type,
    status,
    created_at,
    updated_at;

-- name: GetApplicationByTrackingNumber :one
SELECT id,
       tracking_number,
       type,
       status,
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
    id,
    tracking_number,
    type,
    status,
    created_at,
    updated_at;