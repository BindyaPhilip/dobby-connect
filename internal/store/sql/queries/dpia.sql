-- name: UpsertDpia :one
INSERT INTO data_protection_impact_assessment (application_id,
                                               registry_id,
                                               processing_activity_description,
                                               processing_activity_purpose,
                                               processing_activity_legal_basis,
                                               data_collected_secondary_purpose,
                                               secondary_processing_legal_basis,
                                               function_creep_prevention,
                                               individual_processing_benefits,
                                               company_processing_benefits, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, now(), now())
ON CONFLICT (application_id) DO UPDATE
    SET processing_activity_description  = EXCLUDED.processing_activity_description,
        processing_activity_purpose      = EXCLUDED.processing_activity_purpose,
        processing_activity_legal_basis  = EXCLUDED.processing_activity_legal_basis,
        data_collected_secondary_purpose = EXCLUDED.data_collected_secondary_purpose,
        secondary_processing_legal_basis = EXCLUDED.secondary_processing_legal_basis,
        function_creep_prevention        = EXCLUDED.function_creep_prevention,
        individual_processing_benefits   = EXCLUDED.individual_processing_benefits,
        company_processing_benefits      = EXCLUDED.company_processing_benefits,
        updated_at                       = now()
RETURNING *;



-- name: GetDpiaFullByTrackingNumber :one
SELECT b.*,
       r.name,
       r.email,
       r.street_address,
       r.phone,
       r.village_id,
       r.registration_number,
       a.id                              AS application_id,
       a.tracking_number,
       a.status                          AS application_status,
       a.created_at                      AS application_created_at,
       a.updated_at                      AS application_updated_at
FROM data_protection_impact_assessment b
         JOIN applications a ON a.id = b.application_id
         JOIN registry r ON b.registry_id = r.id
WHERE a.tracking_number = $1;

-- name: GetDpiaByID :one
SELECT *
FROM data_protection_impact_assessment
WHERE id = $1;

-- name: GetDpiaByTrackingNumber :one
SELECT dpia.*,
       a.tracking_number,
       a.status as application_status
FROM data_protection_impact_assessment dpia
         JOIN applications a ON dpia.application_id = a.id
WHERE a.tracking_number = $1;

-- name: GetDpiaByApplicationID :one
SELECT *
FROM data_protection_impact_assessment
WHERE application_id = $1;


-- name: ListDpiaApplications :many
SELECT b.*,
       r.name,
       r.email,
       r.street_address,
       r.phone,
       r.village_id,
       a.id                              AS application_id,
       get_application_handlers(a.id) AS handlers,
       a.tracking_number,
       a.status                          AS application_status,
       a.created_at                      AS application_created_at,
       a.updated_at                      AS application_updated_at
FROM data_protection_impact_assessment b
         JOIN applications a ON a.id = b.application_id
         JOIN registry r ON b.registry_id = r.id
WHERE (NOT COALESCE(@has_search::boolean, false)
    OR CONCAT_WS(
               ' ',
               a.tracking_number,
               r.name, r.email, r.street_address, r.phone
       ) ILIKE '%' || @search::text || '%'
    )
  AND (a.status !='DRAFT' AND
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
  AND (@start_date::timestamp = '0001-01-01 00:00:00' OR b.created_at >= @start_date::timestamp)
  AND (@end_date::timestamp = '0001-01-01 00:00:00' OR b.created_at <= @end_date::timestamp)
ORDER BY a.created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountDpiaApplications :one
SELECT COUNT(*) AS total
FROM data_protection_impact_assessment b
         JOIN applications a ON a.id = b.application_id
         JOIN registry r ON b.registry_id = r.id
WHERE (NOT COALESCE(@has_search::boolean, false)
    OR CONCAT_WS(
               ' ',
               a.tracking_number,
               r.name, r.email, r.street_address, r.phone
       ) ILIKE '%' || @search::text || '%'
    )
  AND (a.status !='DRAFT' AND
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
  AND (@start_date::timestamp = '0001-01-01 00:00:00' OR b.created_at >= @start_date::timestamp)
  AND (@end_date::timestamp = '0001-01-01 00:00:00' OR b.created_at <= @end_date::timestamp);




