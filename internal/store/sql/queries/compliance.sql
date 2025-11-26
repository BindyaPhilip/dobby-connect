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
SELECT c.id                              AS id,
       c.application_id,
       c.report_month,
       c.report_year,
       c.overview,
       c.conclusion_text,
       c.filename,
       (SELECT JSON_AGG(
                       JSON_BUILD_OBJECT('name', ac.name,
                                         'status', atq.status,
                                         'approvalLevel', atq.approval_level,
                                         'type', atq.type,
                                         'createdAt', atq.created_at
                       )
               )
        FROM application_task_queue atq
                 JOIN auth.user_profiles ac ON ac.user_id = atq.to_user_id
        WHERE atq.application_id = a.id ORDER BY atq.created_at DESC) AS handlers,
       r.name,
       r.email,
       r.phone,
       r.updated_at                      AS business_updated_at,
       a.tracking_number,
       a.type                            AS application_type,
       a.status                          AS application_status,
       a.created_at                      AS application_created_at,
       a.updated_at                      AS application_updated_at,
       c.approved_at                     AS approved_at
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
GROUP BY c.id, r.id, a.id, r.created_at -- Group by all non-aggregated columns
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
  AND (@end_date::timestamp = '0001-01-01 00:00:00' OR r.created_at <= @end_date::timestamp);

-- name: UpdateComplianceFileName :one
UPDATE complaince
SET filename   = $2,
    updated_at = now()
WHERE id = $1
RETURNING *;