-- name: UpsertRemedialActionPlan :one
INSERT INTO remedial_action_plan (compliance_id, registry_id, application_id, description, file_name, created_at,
                                  updated_at)
VALUES ($1, $2, $3, $4, $5, now(), now())
ON CONFLICT (application_id) DO UPDATE
    SET compliance_id = EXCLUDED.compliance_id,
        description   = EXCLUDED.description,
        file_name     = EXCLUDED.file_name,
        updated_at    = now()
RETURNING *;


-- name: GetRemedialActionPlanByTrackingNumber :one
SELECT rap.id             AS id,
       rap.application_id,
       rap.compliance_id,
       rap.file_name,
       rap.description,
       a.tracking_number,
       a2.tracking_number as compliance_tracking_number,
       a.type             AS application_type,
       a.status           AS application_status,
       a.created_at       AS application_created_at,
       a.updated_at       AS application_updated_at
FROM remedial_action_plan rap
         JOIN complaince comp ON comp.id = rap.compliance_id
         JOIN applications a ON a.id = rap.application_id
         JOIN applications a2 ON a2.id = comp.application_id
WHERE a.tracking_number = $1::text;

-- name: GetRemedialActionPlanByApplicationID :one
SELECT c.id         AS id,
       c.application_id,
       c.file_name,
       c.description,
       a.tracking_number,
       a.type       AS application_type,
       a.status     AS application_status,
       a.created_at AS application_created_at,
       a.updated_at AS application_updated_at
FROM remedial_action_plan c
         JOIN applications a ON a.id = c.application_id
WHERE c.application_id = $1::uuid;


-- name: ListRemedialActionPlans :many
SELECT c.id                              AS id,
       c.application_id,
       r.name,
       r.email,
       r.phone,
       c.file_name,
       c.description,
       c.compliance_id,
       (SELECT JSON_AGG(
                       JSON_BUILD_OBJECT('name', ac.name,
                                         'status', atq.status,
                                         'approvalLevel', atq.approval_level,
                                         'type',atq.type,
                                         'createdAt', atq.created_at
                       )
               )
        FROM application_task_queue atq
                 JOIN auth.user_profiles ac ON ac.user_id = atq.to_user_id
        WHERE atq.application_id = a.id ORDER BY atq.created_at DESC) AS handlers,
       a.tracking_number,
       a.type                            AS application_type,
       a.status                          AS application_status,
       a.created_at                      AS application_created_at,
       a.updated_at                      AS application_updated_at
FROM remedial_action_plan c
         JOIN applications a ON a.id = c.application_id
         JOIN registry r ON r.id = c.registry_id
WHERE (NOT COALESCE(@has_search::boolean, false)
    OR CONCAT_WS(
               ' ',
               r.name,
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

  AND (@start_date::timestamp = '0001-01-01 00:00:00' OR c.created_at >= @start_date::timestamp)
  AND (@end_date::timestamp = '0001-01-01 00:00:00' OR c.created_at <= @end_date::timestamp)
ORDER BY c.created_at DESC
LIMIT $1 OFFSET $2;

-- name: ListRemedialActionPlansCount :one
SELECT COUNT(*) AS total
FROM remedial_action_plan c
         JOIN applications a ON a.id = c.application_id
         JOIN registry r ON r.id = c.registry_id
WHERE (NOT COALESCE(@has_search::boolean, false)
    OR CONCAT_WS(
               ' ',
               r.name,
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
  AND (@start_date::timestamp = '0001-01-01 00:00:00' OR c.created_at >= @start_date::timestamp)
  AND (@end_date::timestamp = '0001-01-01 00:00:00' OR c.created_at <= @end_date::timestamp);

-- name: UpdateRemedialActionPlanFileName :one
UPDATE remedial_action_plan
SET file_name  = $2,
    updated_at = now()
WHERE id = $1
RETURNING *;
