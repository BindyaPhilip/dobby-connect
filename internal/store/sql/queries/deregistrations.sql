-- name: CreateDeRegistration :one
INSERT INTO deregistration (application_id,
                            registry_id,
                            applicant_name,
                            applicant_email,
                            applicant_phone,
                            applicant_title,
                            reason,
                            deletion_plan,
                            additional_comments)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING
    *;


-- name: UpsertDeRegistration :one
INSERT INTO deregistration (application_id,
                            registry_id,
                            applicant_name,
                            applicant_email,
                            applicant_phone,
                            applicant_title,
                            reason,
                            deletion_plan,
                            additional_comments)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
ON CONFLICT (application_id) DO UPDATE
    SET applicant_name      = excluded.applicant_name,
        applicant_email     = excluded.applicant_email,
        applicant_phone     = excluded.applicant_phone,
        applicant_title     = excluded.applicant_title,
        reason              = excluded.reason,
        deletion_plan       = excluded.deletion_plan,
        additional_comments = excluded.additional_comments,
        updated_at          = now()
RETURNING *;


-- name: ListDeRegistrations :many
SELECT dr.*,
       get_application_handlers(a.id) AS handlers,
       r.name,
       r.email,
       r.phone,
       a.tracking_number,
       a.status                       AS application_status,
       a.created_at                   AS application_created_at,
       a.updated_at                   AS application_updated_at
FROM deregistration dr
         JOIN applications a ON a.id = dr.application_id
         JOIN registry r ON dr.registry_id = r.id

WHERE (NOT COALESCE(@has_search::boolean, false)
    OR CONCAT_WS(
               ' ',
               dr.applicant_name,
               dr.applicant_email,
               dr.applicant_phone,
               dr.applicant_title,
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
ORDER BY a.created_at DESC
LIMIT $1 OFFSET $2;

-- name: ListDeRegistrationsCount :one
SELECT COUNT(*) AS total
FROM deregistration dr
         JOIN applications a ON a.id = dr.application_id
         JOIN registry r ON dr.registry_id = r.id

WHERE (NOT COALESCE(@has_search::boolean, false)
    OR CONCAT_WS(
               ' ',
               dr.applicant_name,
               dr.applicant_email,
               dr.applicant_phone,
               dr.applicant_title,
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

-- name: GetDeRegistrationByTrackingNumber :one
SELECT dr.*,
       r.name,
       r.email,
       r.type,
       r.phone,
       a.tracking_number,
       a.type                         AS application_type,
       a.status                       AS application_status,
       a.created_at                   AS application_created_at,
       a.updated_at                   AS application_updated_at
FROM deregistration dr
         JOIN applications a ON a.id = dr.application_id
         JOIN registry r ON dr.registry_id = r.id
WHERE a.tracking_number = $1;
