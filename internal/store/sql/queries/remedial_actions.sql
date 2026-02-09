-- name: UpsertRemedialActionPlan :one
INSERT INTO remedial_action_plan (application_id, registry_id, application_type, file_name, description, created_at,
                                  updated_at)
VALUES ($1, $2, $3, $4, $5, now(), now())
ON CONFLICT (application_id) DO UPDATE
    SET application_id   = EXCLUDED.application_id,
        application_type = EXCLUDED.application_type,
        description      = EXCLUDED.description,
        file_name        = EXCLUDED.file_name,
        updated_at       = now()
RETURNING *;

-- name: UpsertComplianceRemedialActionPlan :one
INSERT INTO compliance_remedial_action_plan (remedial_action_plan_id, compliance_id, created_at,
                                             updated_at)
VALUES ($1, $2, now(), now())
ON CONFLICT (remedial_action_plan_id, compliance_id) DO UPDATE
    SET compliance_id           = EXCLUDED.compliance_id,
        remedial_action_plan_id = EXCLUDED.remedial_action_plan_id,
        updated_at              = now()
RETURNING *;

-- name: UpsertDpiaRemedialActionPlan :one
INSERT INTO dpia_remedial_action_plan (remedial_action_plan_id, dpia_id, created_at,
                                       updated_at)
VALUES ($1, $2, now(), now())
ON CONFLICT (remedial_action_plan_id, dpia_id) DO UPDATE
    SET dpia_id                 = EXCLUDED.dpia_id,
        remedial_action_plan_id = EXCLUDED.remedial_action_plan_id,
        updated_at              = now()
RETURNING *;


-- name: GetRemedialActionPlanByTrackingNumber :one
SELECT rap.id       AS id,
       rap.application_id,
       rap.application_type,
       rap.file_name,
       rap.description,
       r.name,
       r.email,
       r.phone,
       a.tracking_number,
       a.status     AS application_status,
       a.created_at AS application_created_at,
       a.updated_at AS application_updated_at
FROM remedial_action_plan rap
         JOIN registry r ON r.id = rap.registry_id
         JOIN applications a ON a.id = rap.application_id
WHERE a.tracking_number = $1::text;


-- name: ListComplianceRemedialActionPlans :many
SELECT crap.id                                      AS id,
       rap.application_id,
       r.name,
       r.email,
       r.phone,
       rap.file_name,
       rap.description,
       crap.compliance_id,
       comp.overview,
       comp.report_month,
       comp.report_year,
       get_application_handlers(rap.application_id) AS handlers,
       a.tracking_number,
       a.status                                        application_status,
       crap.created_at,
       crap.updated_at
FROM compliance_remedial_action_plan crap
         JOIN remedial_action_plan rap ON crap.remedial_action_plan_id = rap.id
         JOIN compliance comp ON comp.id = crap.compliance_id
         JOIN registry r ON r.id = rap.registry_id
         JOIN applications a ON a.id = rap.application_id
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

  AND (@start_date::timestamp = '0001-01-01 00:00:00' OR crap.created_at >= @start_date::timestamp)
  AND (@end_date::timestamp = '0001-01-01 00:00:00' OR crap.created_at <= @end_date::timestamp)
ORDER BY crap.created_at DESC
LIMIT $1 OFFSET $2;

-- name: ListComplianceRemedialActionPlansCount :one
SELECT COUNT(*) AS total
FROM compliance_remedial_action_plan crap
         JOIN remedial_action_plan rap ON crap.remedial_action_plan_id = rap.id
         JOIN compliance comp ON comp.id = crap.compliance_id
         JOIN registry r ON r.id = rap.registry_id
         JOIN applications a ON a.id = rap.application_id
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

  AND (@start_date::timestamp = '0001-01-01 00:00:00' OR crap.created_at >= @start_date::timestamp)
  AND (@end_date::timestamp = '0001-01-01 00:00:00' OR crap.created_at <= @end_date::timestamp);

-- name: UpdateRemedialActionPlanFileName :one
UPDATE remedial_action_plan
SET file_name  = $2,
    updated_at = now()
WHERE id = $1
RETURNING *;


-- name: ListDpiaRemedialActionPlans :many
SELECT drap.id                                      AS id,
       rap.application_id,
       r.name,
       r.email,
       r.phone,
       rap.file_name,
       rap.description,
       drap.dpia_id,
       dpia.company_processing_benefits,
       dpia.data_collected_secondary_purpose,
       dpia.function_creep_prevention,
       dpia.processing_activity_description,
       dpia.processing_activity_legal_basis,
       dpia.secondary_processing_legal_basis,
       get_application_handlers(rap.application_id) AS handlers,
       a.tracking_number,
       a.status                                        application_status,
       drap.created_at,
       drap.updated_at
FROM dpia_remedial_action_plan drap
         JOIN remedial_action_plan rap ON drap.remedial_action_plan_id = rap.id
         JOIN data_protection_impact_assessment dpia ON dpia.id = drap.dpia_id
         JOIN registry r ON r.id = dpia.registry_id
         JOIN applications a ON a.id = rap.application_id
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

  AND (@start_date::timestamp = '0001-01-01 00:00:00' OR drap.created_at >= @start_date::timestamp)
  AND (@end_date::timestamp = '0001-01-01 00:00:00' OR drap.created_at <= @end_date::timestamp)
ORDER BY drap.created_at DESC
LIMIT $1 OFFSET $2;

-- name: ListDpiaRemedialActionPlansCount :one
SELECT COUNT(*) AS total
FROM dpia_remedial_action_plan drap
         JOIN remedial_action_plan rap ON drap.remedial_action_plan_id = rap.id
         JOIN data_protection_impact_assessment dpia ON dpia.id = drap.dpia_id
         JOIN registry r ON r.id = dpia.registry_id
         JOIN applications a ON a.id = rap.application_id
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

  AND (@start_date::timestamp = '0001-01-01 00:00:00' OR drap.created_at >= @start_date::timestamp)
  AND (@end_date::timestamp = '0001-01-01 00:00:00' OR drap.created_at <= @end_date::timestamp);


-- name: ListRemedialActionPlans :many
SELECT rap.id                                       AS id,
       rap.application_id,
       a.status                                     as application_status,
       a.type                                       as application_type,
       r.name,
       r.email,
       r.phone,
       rap.file_name,
       rap.description,
       get_application_handlers(rap.application_id) AS handlers,
       a.tracking_number,
       rap.created_at,
       rap.updated_at
FROM remedial_action_plan rap
         JOIN registry r ON r.id = rap.registry_id
         JOIN applications a ON a.id = rap.application_id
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

  AND (@start_date::timestamp = '0001-01-01 00:00:00' OR rap.created_at >= @start_date::timestamp)
  AND (@end_date::timestamp = '0001-01-01 00:00:00' OR rap.created_at <= @end_date::timestamp)
ORDER BY rap.created_at DESC
LIMIT $1 OFFSET $2;

-- name: ListRemedialActionPlansCount :one
SELECT COUNT(*) AS total
FROM remedial_action_plan rap
         JOIN registry r ON r.id = rap.registry_id
         JOIN applications a ON a.id = rap.application_id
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

  AND (@start_date::timestamp = '0001-01-01 00:00:00' OR rap.created_at >= @start_date::timestamp)
  AND (@end_date::timestamp = '0001-01-01 00:00:00' OR rap.created_at <= @end_date::timestamp);