-- name: UpsertComplaince :one
INSERT INTO complaince (application_id, registry_id, report_month, report_year, overview)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (application_id) DO UPDATE
    SET report_month = EXCLUDED.report_month,
        report_year  = EXCLUDED.report_year,
        overview     = EXCLUDED.overview,
        updated_at   = now()
RETURNING
    id,
    application_id,
    report_month,
    report_year,
    overview,
    created_at,
    updated_at;


-- name: GetComplainceByTrackingNumber :one
SELECT c.id          AS id,
       a.id          AS application_id,
       c.registry_id AS registry_id,
       c.report_month,
       c.report_year,
       c.overview,
       c.filename,
       r.name,
       c.conclusion_text,
       r.registration_number,
       r.pdpo_registration_number,
       r.street_address,
       r.email,
       r.phone,
       a.tracking_number,
       a.type        AS application_type,
       a.status      AS application_status,
       a.created_at  AS application_created_at,
       a.updated_at  AS application_updated_at
FROM complaince c
         JOIN applications a ON a.id = c.application_id
         JOIN registry r ON r.id = c.registry_id
WHERE a.tracking_number = $1::text;


-- name: GetComplainceByID :one
SELECT c.id          AS id,
       a.id          AS application_id,
       c.registry_id AS registry_id,
       c.report_month,
       c.report_year,
       c.overview,
       c.filename,
       r.name,
       c.conclusion_text,
       r.registration_number,
       r.pdpo_registration_number,
       r.street_address,
       r.email,
       r.phone,
       a.tracking_number,
       a.type        AS application_type,
       a.status      AS application_status,
       a.created_at  AS application_created_at,
       a.updated_at  AS application_updated_at
FROM complaince c
         JOIN applications a ON a.id = c.application_id
         JOIN registry r ON r.id = c.registry_id
WHERE c.id = $1::uuid;

-- name: GetComplainceByApplicationID :one
SELECT c.id          AS id,
       a.id          AS application_id,
       c.registry_id AS registry_id,
       c.report_month,
       c.report_year,
       c.overview,
       c.filename,
       c.conclusion_text,
       r.pdpo_registration_number,
       r.registration_number,
       r.street_address,
       r.name,
       a.tracking_number,
       a.type        AS application_type,
       a.status      AS application_status,
       a.created_at  AS application_created_at,
       a.updated_at  AS application_updated_at
FROM complaince c
         JOIN applications a ON a.id = c.application_id
         JOIN registry r ON r.id = c.registry_id
WHERE a.id = $1::uuid;

-- name: UpdateComplainceConclusion :exec
UPDATE complaince
SET conclusion_text = $2
WHERE id = $1;

-- name: ListCompliances :many
SELECT c.id             AS id,
       c.application_id,
       c.report_month,
       c.report_year,
       c.overview,
       c.conclusion_text,
       c.filename,
       -- Get all handlers who ever worked on this application
       ARRAY_AGG(DISTINCT ac.name) FILTER (WHERE ac.name IS NOT NULL) AS handlers,
       r.name,
       r.email,
       r.phone,
       r.updated_at     AS business_updated_at,
       a.tracking_number,
       a.type           AS application_type,
       a.status         AS application_status,
       a.created_at     AS application_created_at,
       a.updated_at     AS application_updated_at,
       c.approved_at    AS approved_at
FROM complaince c
         JOIN applications a ON a.id = c.application_id
         LEFT JOIN application_task_queue atq ON atq.application_id = c.application_id
         LEFT JOIN auth.user_profiles ac ON ac.user_id = atq.to_user_id
         JOIN registry r ON r.id = c.registry_id
WHERE (NOT COALESCE(@has_search::boolean, false)
    OR CONCAT_WS(
               ' ',
               r.email,
               r.phone,
               r.street_address,
               r.category,
               a.tracking_number,
               a.type,
               a.status
       ) ILIKE '%' || @search::text || '%'
    )
  AND (
    (NOT COALESCE(@has_status::boolean, false)
        OR a.status = @status
        )
    )
  AND (
    (NOT COALESCE(@has_user_id::boolean, false)
        OR a.user_id = @user_id
        )
    )
  AND (@start_date::timestamp = '0001-01-01 00:00:00' OR r.created_at >= @start_date::timestamp)
  AND (@end_date::timestamp = '0001-01-01 00:00:00' OR r.created_at <= @end_date::timestamp)
GROUP BY
    c.id,
    c.application_id,
    c.report_month,
    c.report_year,
    c.overview,
    c.conclusion_text,
    c.filename,
    c.approved_at,
    r.id,
    r.name,
    r.email,
    r.phone,
    r.updated_at,
    r.created_at,
    a.id,
    a.tracking_number,
    a.type,
    a.status,
    a.created_at,
    a.updated_at -- Group by all non-aggregated columns
ORDER BY r.created_at DESC
LIMIT $1 OFFSET $2;

-- name: ListCompliancesCount :one
SELECT COUNT(*) AS total
FROM complaince c
         JOIN applications a ON a.id = c.application_id
         JOIN registry r ON r.id = c.registry_id
WHERE (NOT COALESCE(@has_search::boolean, false)
    OR CONCAT_WS(
               ' ',
               r.email,
               r.phone,
               r.street_address,
               r.category,
               a.tracking_number,
               a.type,
               a.status
       ) ILIKE '%' || @search::text || '%'
    )
  AND (
    (NOT COALESCE(@has_status::boolean, false)
        OR (
         a.status = @status
         ))
    )
  AND (
    (NOT COALESCE(@has_user_id::boolean, false)
        OR (
         a.user_id = @user_id
         ))
    )
  AND (@start_date::timestamp = '0001-01-01 00:00:00' OR r.created_at >= @start_date::timestamp)
  AND (@end_date::timestamp = '0001-01-01 00:00:00' OR r.created_at <= @end_date::timestamp)
GROUP BY
    c.id,
    c.application_id,
    c.report_month,
    c.report_year,
    c.overview,
    c.conclusion_text,
    c.filename,
    c.approved_at,
    r.id,
    r.name,
    r.email,
    r.phone,
    r.updated_at,
    r.created_at,
    a.id,
    a.tracking_number,
    a.type,
    a.status,
    a.created_at,
    a.updated_at; -- Group by all non-aggregated columns

-- name: UpdateComplianceFileName :one
UPDATE complaince
SET filename   = $2,
    updated_at = now()
WHERE id = $1
RETURNING *;