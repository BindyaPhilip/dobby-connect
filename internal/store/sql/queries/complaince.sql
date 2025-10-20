-- name: UpsertComplaince :one
INSERT INTO complaince (application_id,registry_id, report_month, report_year, overview)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (application_id) DO UPDATE
    SET report_month                  = EXCLUDED.report_month,
        report_year                 = EXCLUDED.report_year,
        overview                 = EXCLUDED.overview,
        updated_at            = now()
RETURNING
    id,
    application_id,
    report_month,
    report_year,
    overview,
    created_at,
    updated_at;



-- name: GetComplainceByTrackingNumber :one
SELECT r.id         AS id,
       a.id         AS application_id,
       r.report_month,
       r.report_year,
       r.overview,
       r.conclusion_text,
       a.tracking_number,
       a.type       AS application_type,
       a.status     AS application_status,
       a.created_at AS application_created_at,
       a.updated_at AS application_updated_at
FROM complaince r
         JOIN applications a ON a.id = r.application_id
WHERE a.tracking_number = $1::text;

-- name: GetComplainceByApplicationID :one
SELECT r.id         AS id,
       a.id         AS application_id,
       r.report_month,
       r.report_year,
       r.overview,
       r.conclusion_text,
       a.tracking_number,
       a.type       AS application_type,
       a.status     AS application_status,
       a.created_at AS application_created_at,
       a.updated_at AS application_updated_at
FROM complaince r
         JOIN applications a ON a.id = r.application_id
WHERE a.id = $1::uuid;

-- name: UpdateComplainceConclusion :exec
UPDATE complaince SET conclusion_text = $2 WHERE id = $1;

