-- name: CreateCertification :one
INSERT INTO certification (
    application_id,
    registry_id,
    certification_type,
    purpose,
    sections,
    applicant_name,
    applicant_email,
    applicant_phone,
    applicant_place
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING *;

-- name: UpsertCertification :one
INSERT INTO certification (
    application_id,
    registry_id,
    certification_type,
    purpose,
    sections,
    applicant_name,
    applicant_email,
    applicant_phone,
    applicant_place
) VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
ON CONFLICT (application_id) DO UPDATE
    SET registry_id = excluded.registry_id,
        certification_type = excluded.certification_type,
        purpose = excluded.purpose,
        sections = excluded.sections,
        applicant_name = excluded.applicant_name,
        applicant_email = excluded.applicant_email,
        applicant_phone = excluded.applicant_phone,
        applicant_place = excluded.applicant_place,
        updated_at = CURRENT_TIMESTAMP
RETURNING *;

-- name: ListCertifications :many
SELECT ct.*,
       get_application_handlers(a.id) AS handlers,
       r.name,
       r.email,
       r.phone,
       a.tracking_number,
       a.status                       AS application_status,
       a.created_at                   AS application_created_at,
       a.updated_at                   AS application_updated_at
FROM certification ct
         JOIN applications a ON a.id = ct.application_id
         JOIN registry r ON ct.registry_id = r.id

WHERE (NOT COALESCE(@has_search::boolean, false)
    OR CONCAT_WS(
               ' ',
               ct.applicant_name,
               ct.applicant_email,
               ct.applicant_phone,
               a.tracking_number,
               a.type,
               a.status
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
         r.user_id = @user_id
         ))
    )
  AND (@start_date::timestamp = '0001-01-01 00:00:00' OR ct.created_at >= @start_date::timestamp)
  AND (@end_date::timestamp = '0001-01-01 00:00:00' OR ct.created_at <= @end_date::timestamp)
ORDER BY a.created_at DESC
LIMIT $1 OFFSET $2;

-- name: ListCertificationCount :one
SELECT COUNT(*) AS total
FROM certification ct
         JOIN applications a ON a.id = ct.application_id
         JOIN registry r ON ct.registry_id = r.id

WHERE (NOT COALESCE(@has_search::boolean, false)
    OR CONCAT_WS(
               ' ',
               ct.applicant_name,
               ct.applicant_email,
               ct.applicant_phone,
               a.tracking_number,
               a.type,
               a.status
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
         r.user_id = @user_id
         ))
    )
  AND (@start_date::timestamp = '0001-01-01 00:00:00' OR ct.created_at >= @start_date::timestamp)
  AND (@end_date::timestamp = '0001-01-01 00:00:00' OR ct.created_at <= @end_date::timestamp);

-- name: GetCertificationByTrackingNumber :one
SELECT
    ct.*,
    r.name,
    r.email,
    r.type,
    r.phone,
    r.date_of_effect,
    r.registration_number,
    a.tracking_number,
    a.type AS application_type,
    a.status AS application_status,
    a.created_at AS application_created_at,
    a.updated_at AS application_updated_at
FROM certification ct
         JOIN applications a ON a.id = ct.application_id
         JOIN registry r ON ct.registry_id = r.id
WHERE a.tracking_number = $1;

-- name: UpdateCertificationFileName :exec
UPDATE certification
SET file_name = $2,
    updated_at = CURRENT_TIMESTAMP
WHERE id = $1
RETURNING *;