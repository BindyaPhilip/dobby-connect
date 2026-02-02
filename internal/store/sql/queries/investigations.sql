-- name: CreateInvestigation :one
INSERT INTO investigations (application_id,comment,
                     created_at,
                    updated_at)
VALUES ($1, $2,  now(), now())
RETURNING *;

-- name: GetInvestigationByTrackingNumber :one
SELECT ig.*,
       a.tracking_number,
       a.status as application_status
FROM investigations ig
         JOIN applications a ON ig.application_id = a.id
WHERE a.tracking_number = $1;


-- name: UpdateInvestigationReport :exec
UPDATE investigations SET dpp_comment = $3, dpp_report_filename= $2 WHERE application_id= $1;
