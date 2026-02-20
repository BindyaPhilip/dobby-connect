-- name: UpsertComplaint :one
INSERT INTO complaints (application_id,
                        organization_id,
                        description,
                        organization_name,
                        organization_email,
                        organization_address,
                        organization_phone,
                        is_customer,
                        complained_before,
                        previous_tracking_number,
                        previous_communication_model,
                        previous_contact_first_name,
                        previous_contact_last_name,
                        previous_contact_email,
                        previous_contact_phone,
                        created_at,
                        updated_at)
VALUES ($1, $2, $3, $4,
        $5, $6, $7, $8,
        $9, $10, $11,
        $12, $13, $14, $15,
        now(), now())
ON CONFLICT (application_id)
    DO UPDATE SET organization_id              = EXCLUDED.organization_id,
                  organization_name            = EXCLUDED.organization_name,
                  organization_email           = EXCLUDED.organization_email,
                  organization_address         = EXCLUDED.organization_address,
                  organization_phone           = EXCLUDED.organization_phone,
                  description                  = EXCLUDED.description,
                  is_customer                  = EXCLUDED.is_customer,
                  complained_before            = EXCLUDED.complained_before,
                  previous_tracking_number     = EXCLUDED.previous_tracking_number,
                  previous_communication_model = EXCLUDED.previous_communication_model,
                  previous_contact_first_name  = EXCLUDED.previous_contact_first_name,
                  previous_contact_last_name   = EXCLUDED.previous_contact_last_name,
                  previous_contact_email       = EXCLUDED.previous_contact_email,
                  previous_contact_phone       = EXCLUDED.previous_contact_phone,
                  updated_at                   = now()
RETURNING *;


-- name: GetComplaintByTrackingNumber :one
SELECT c.*,
       a.tracking_number,
       a.status AS application_status,
       ig.dpp_report_filename,
       ig.dpp_comment,
       ig.comment

FROM complaints c
         JOIN applications a ON c.application_id = a.id
         LEFT JOIN investigations ig ON c.application_id = ig.application_id
WHERE a.tracking_number = $1;


-- name: UpsertPersonMakingComplaint :one
INSERT INTO person_making_complaint (complaint_id,
                                     first_name,
                                     last_name,
                                     email_address,
                                     phone_number,
                                     age_bracket,
                                     gender,
                                     village_id,
                                     country_id,
                                     address,
                                     street,
                                     is_individual,
                                     representative_name,
                                     letter_of_instruction,
                                     created_at,
                                     updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, now(), now())
ON CONFLICT (complaint_id)
    DO UPDATE SET first_name           = EXCLUDED.first_name,
                  last_name            = EXCLUDED.last_name,
                  email_address        = EXCLUDED.email_address,
                  phone_number         = EXCLUDED.phone_number,
                  age_bracket          = EXCLUDED.age_bracket,
                  gender               = EXCLUDED.gender,
                  village_id           = EXCLUDED.village_id,
                  country_id           = EXCLUDED.country_id,
                  address              = EXCLUDED.address,
                  street               = EXCLUDED.street,
                  is_individual        = EXCLUDED.is_individual,
                  representative_name= EXCLUDED.representative_name,
                  letter_of_instruction= EXCLUDED.letter_of_instruction,
                  updated_at           = now()
RETURNING *
;


-- name: GetPersonMakingComplaintByComplaintID :one
SELECT *
FROM person_making_complaint
WHERE complaint_id = $1;

-- name: GetPersonMakingComplaintByTrackingNumber :one
SELECT *
FROM person_making_complaint pmc
         JOIN complaints cp ON pmc.complaint_id = cp.id
         JOIN applications a ON a.id = cp.application_id
WHERE a.tracking_number = $1;

-- name: DeletePersonalDataAffectedByComplaintID :exec
DELETE
FROM complaint_personal_data_affected
WHERE complaint_id = $1;

-- name: CreatePersonalDataAffected :one
INSERT INTO complaint_personal_data_affected (complaint_id,
                                              data_collection_id,
                                              name,
                                              options,
                                              other_data_category,
                                              created_at,
                                              updated_at)
VALUES ($1, $2, $3, $4, $5, now(), now())
RETURNING id, complaint_id, data_collection_id, name, options, created_at, updated_at;

-- name: GetPersonalDataAffectedByComplaintID :many
SELECT *
FROM complaint_personal_data_affected
WHERE complaint_id = $1;

-- name: GetPersonalDataAffectedByTrackingNumber :many
SELECT *
FROM complaint_personal_data_affected cdc
         JOIN complaints cp ON cdc.complaint_id = cp.id
         JOIN applications a ON a.id = cp.application_id
WHERE a.tracking_number = $1;

-- name: UpdateComplaintFileName :exec
UPDATE complaints
SET file_name  = $2,
    updated_at = NOW()
WHERE id = $1;

-- name: GetComplaintByApplicationID :one
SELECT *
FROM complaints
WHERE application_id = $1
LIMIT 1;

-- name: ListComplaints :many
SELECT c.id                           AS complaint_id,
       a.id                           AS application_id,
       a.tracking_number,
       get_application_handlers(a.id) AS handlers,
       a.status                       AS application_status,
       c.created_at                   AS complaint_created_at,
       c.updated_at                   AS complaint_updated_at,
       c.organization_name,
       c.organization_email,
       pmc.first_name,
       pmc.last_name,
       pmc.email_address              AS person_email,
       pmc.phone_number               AS person_phone
FROM complaints c
         JOIN applications a ON a.id = c.application_id
         JOIN person_making_complaint pmc ON pmc.complaint_id = c.id
         LEFT JOIN registry r ON c.organization_id = r.id

WHERE (NOT COALESCE(@has_search::boolean, false)
    OR CONCAT_WS(
               ' ',
               a.tracking_number,
               a.type,
               a.status,
               pmc.first_name, pmc.last_name, pmc.email_address, pmc.phone_number
       ) ILIKE '%' || @search::text || '%'
    )
  AND (a.status != 'DRAFT' AND
       (NOT COALESCE(@has_status::boolean, false)
           OR (
            a.status = @status
            ))
    )
  AND (NOT COALESCE(@has_user_id::boolean, false)
    OR (
           r.user_id = @user_id
           ))

  AND (@start_date::timestamp = '0001-01-01 00:00:00' OR c.created_at >= @start_date::timestamp)
  AND (@end_date::timestamp = '0001-01-01 00:00:00' OR c.created_at <= @end_date::timestamp)
ORDER BY CASE
             WHEN a.status = 'UNDER_REVIEW' THEN 1
             WHEN a.status = 'QUERIED' THEN 2
             WHEN a.status = 'SUBMITTED' THEN 3
             ELSE 4
             END
LIMIT $1 OFFSET $2;

-- name: CountComplaints :one
SELECT COUNT(*) AS total
FROM complaints c
         JOIN applications a ON a.id = c.application_id
         JOIN person_making_complaint pmc ON pmc.complaint_id = c.id
         LEFT JOIN registry r ON c.organization_id = r.id

WHERE (NOT COALESCE(@has_search::boolean, false)
    OR CONCAT_WS(
               ' ',
               a.tracking_number,
               a.type,
               a.status,
               pmc.first_name, pmc.last_name, pmc.email_address, pmc.phone_number
       ) ILIKE '%' || @search::text || '%'
    )
  AND (a.status != 'DRAFT' AND
       (NOT COALESCE(@has_status::boolean, false)
           OR (
            a.status = @status
            ))
    )
  AND (NOT COALESCE(@has_organization_id::boolean, false)
    OR (
           c.organization_id = @organization_id
           ))
  AND (NOT COALESCE(@has_user_id::boolean, false)
    OR (
           r.user_id = @user_id
           ))
  AND (@start_date::timestamp = '0001-01-01 00:00:00' OR c.created_at >= @start_date::timestamp)
  AND (@end_date::timestamp = '0001-01-01 00:00:00' OR c.created_at <= @end_date::timestamp);

-- name: UpdateComplaintDecisionFileName :exec
UPDATE complaints
SET decision_filename = $2
WHERE id = $1;

-- name: UpdateComplaintDecision :exec
UPDATE complaints
SET decision = $2
WHERE id = $1;

-- name: ListComplaintsUnderInvestigation :many
SELECT c.id                           AS complaint_id,
       a.id                           AS application_id,
       a.tracking_number,
       get_application_handlers(a.id) AS handlers,
       a.status                       AS application_status,
       c.created_at                   AS complaint_created_at,
       c.updated_at                   AS complaint_updated_at,
       c.organization_name,
       c.organization_email,
       pmc.first_name,
       pmc.last_name,
       pmc.email_address              AS person_email,
       pmc.phone_number               AS person_phone,
       ig.comment,
       ig.dpp_comment,
       ig.dpp_report_filename
FROM complaints c
         JOIN applications a ON a.id = c.application_id
         JOIN investigations ig ON ig.application_id = c.application_id
         JOIN person_making_complaint pmc ON pmc.complaint_id = c.id

WHERE (NOT COALESCE(@has_search::boolean, false)
    OR CONCAT_WS(
               ' ',
               a.tracking_number,
               a.type,
               a.status,
               pmc.first_name, pmc.last_name, pmc.email_address, pmc.phone_number
       ) ILIKE '%' || @search::text || '%'
    )
  AND (a.status != 'DRAFT' AND
       (NOT COALESCE(@has_status::boolean, false)
           OR (
            a.status = @status
            ))
    )
  AND (@start_date::timestamp = '0001-01-01 00:00:00' OR c.created_at >= @start_date::timestamp)
  AND (@end_date::timestamp = '0001-01-01 00:00:00' OR c.created_at <= @end_date::timestamp)
ORDER BY a.created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountComplaintsUnderInvestigation :one
SELECT COUNT(*) AS total
FROM complaints c
         JOIN applications a ON a.id = c.application_id
         JOIN investigations ig ON ig.application_id = c.application_id
         JOIN person_making_complaint pmc ON pmc.complaint_id = c.id

WHERE (NOT COALESCE(@has_search::boolean, false)
    OR CONCAT_WS(
               ' ',
               a.tracking_number,
               a.type,
               a.status,
               pmc.first_name, pmc.last_name, pmc.email_address, pmc.phone_number
       ) ILIKE '%' || @search::text || '%'
    )
  AND (a.status != 'DRAFT' AND
       (NOT COALESCE(@has_status::boolean, false)
           OR (
            a.status = @status
            ))
    )
  AND (NOT COALESCE(@has_organization_id::boolean, false)
    OR (
           c.organization_id = @organization_id
           ))
  AND (@start_date::timestamp = '0001-01-01 00:00:00' OR c.created_at >= @start_date::timestamp)
  AND (@end_date::timestamp = '0001-01-01 00:00:00' OR c.created_at <= @end_date::timestamp);

-- name: CreateComplaintNature :one
INSERT INTO complaint_natures (complaint_id, nature_id, other_nature_description)
VALUES ($1, $2, $3)
returning *;

-- name: DeleteComplaintNaturesByComplaintId :exec
DELETE
FROM complaint_natures
WHERE complaint_id = $1;

-- name: ListComplaintNaturesByComplaintId :many
SELECT cn.*, nc.name, ct.name as type_name, nc.complaint_type_id
FROM complaint_natures cn
         JOIN nature_of_complaints nc on cn.nature_id = nc.id
         JOIN complaint_types ct on ct.id = nc.complaint_type_id
WHERE cn.complaint_id = $1
order by cn.created_at;