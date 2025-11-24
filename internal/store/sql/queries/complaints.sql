-- name: GetComplaintTypeByID :one
SELECT id, code, label, is_editable, created_at, updated_at
FROM complaint_types
WHERE id = $1;


-- name: UpsertComplaint :one
INSERT INTO complaints (application_id,
                        complaint_type_id,
                        organization_id,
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
        $12, $13, $14,
        $15, now(), now())
ON CONFLICT (application_id)
    DO UPDATE SET complaint_type_id            = EXCLUDED.complaint_type_id,
                  organization_id              = EXCLUDED.organization_id,
                  organization_name            = EXCLUDED.organization_name,
                  organization_email           = EXCLUDED.organization_email,
                  organization_address         = EXCLUDED.organization_address,
                  organization_phone           = EXCLUDED.organization_phone,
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


-- name: ListComplaintTypes :many
SELECT id, code, label, is_editable, created_at, updated_at
FROM complaint_types
ORDER BY label ASC;

-- name: GetComplaintByTrackingNumber :one
SELECT c.*,
       a.tracking_number,
       ct.code  AS complaint_type_name,
       a.status AS application_status
FROM complaints c
         JOIN applications a ON c.application_id = a.id
         LEFT JOIN complaint_types ct ON c.complaint_type_id = ct.id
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
                                     street,
                                     submission_type,
                                     created_at,
                                     updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, now(), now())
ON CONFLICT (complaint_id)
    DO UPDATE SET first_name      = EXCLUDED.first_name,
                  last_name       = EXCLUDED.last_name,
                  email_address   = EXCLUDED.email_address,
                  phone_number    = EXCLUDED.phone_number,
                  age_bracket     = EXCLUDED.age_bracket,
                  gender          = EXCLUDED.gender,
                  village_id      = EXCLUDED.village_id,
                  street          = EXCLUDED.street,
                  submission_type = EXCLUDED.submission_type,
                  updated_at      = now()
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
FROM complaint_data_collections
WHERE complaint_id = $1;

-- name: CreateComplaintDataCollection :one
INSERT INTO complaint_data_collections (complaint_id,
                                        data_collection_id,
                                        name,
                                        options,
                                        created_at,
                                        updated_at)
VALUES ($1, $2, $3, $4, now(), now())
RETURNING id, complaint_id, data_collection_id, name, options, created_at, updated_at;

-- name: GetPersonalDataAffectedByComplaintID :many
SELECT *
FROM complaint_data_collections
WHERE complaint_id = $1;

-- name: GetPersonalDataAffectedByTrackingNumber :many
SELECT *
FROM complaint_data_collections cdc
         JOIN complaints cp ON cdc.complaint_id = cp.id
         JOIN applications a ON a.id = cp.application_id
WHERE a.tracking_number = $1;

-- name: UpsertComplaintAttachment :one
INSERT INTO complaints_attachments (complaint_id,
                                    key,
                                    file_name,
                                    created_at,
                                    updated_at)
VALUES ($1, $2, $3, now(), now())
ON CONFLICT (complaint_id, key)
    DO UPDATE SET file_name  = EXCLUDED.file_name,
                  updated_at = now()
RETURNING id, complaint_id, key, file_name, created_at, updated_at;

-- name: GetComplaintAttachmentsByComplaintID :many
SELECT id,
       complaint_id,
       key,
       file_name,
       created_at,
       updated_at
FROM complaints_attachments
WHERE complaint_id = $1;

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
SELECT c.id                                                           AS complaint_id,
       a.id                                                           AS application_id,
       a.tracking_number,
       ARRAY_AGG(DISTINCT ac.name) FILTER (WHERE ac.name IS NOT NULL) AS handlers,
       a.status                                                       AS application_status,
       ct.code                                                        AS complaint_type_code,
       ct.label                                                       AS complaint_type_label,
       c.created_at                                                   AS complaint_created_at,
       c.updated_at                                                   AS complaint_updated_at,
       c.organization_name,
       c.organization_email,
       pmc.first_name,
       pmc.last_name,
       pmc.email_address                                              AS person_email,
       pmc.phone_number                                               AS person_phone,
       pmc.submission_type
FROM complaints c
         JOIN applications a ON a.id = c.application_id
         JOIN complaint_types ct ON ct.id = c.complaint_type_id
         JOIN person_making_complaint pmc ON pmc.complaint_id = c.id
         LEFT JOIN application_task_queue atq ON atq.application_id = c.application_id
         LEFT JOIN auth.user_profiles ac ON ac.user_id = atq.to_user_id

WHERE (NOT COALESCE(@has_search::boolean, false)
    OR CONCAT_WS(
               ' ',
               a.tracking_number,
               a.type,
               a.status,
               pmc.first_name, pmc.last_name, pmc.email_address, pmc.phone_number, ct.code, ct.label
       ) ILIKE '%' || @search::text || '%'
    )
  AND (
    (NOT COALESCE(@has_status::boolean, false)
        OR (
         a.status = @status
         ))
    )
  AND (@start_date::timestamp = '0001-01-01 00:00:00' OR c.created_at >= @start_date::timestamp)
  AND (@end_date::timestamp = '0001-01-01 00:00:00' OR c.created_at <= @end_date::timestamp)
GROUP BY c.id,
         c.created_at,
         c.updated_at,
         c.organization_name,
         c.organization_email,
         a.id,
         a.tracking_number,
         a.status,
         a.created_at,
         ct.id,
         ct.code,
         ct.label,
         pmc.id,
         pmc.first_name,
         pmc.last_name,
         pmc.email_address,
         pmc.phone_number,
         pmc.submission_type
ORDER BY a.created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountComplaints :one
SELECT COUNT(*) AS total
FROM complaints c
         JOIN applications a ON a.id = c.application_id
         JOIN complaint_types ct ON ct.id = c.complaint_type_id
         JOIN person_making_complaint pmc ON pmc.complaint_id = c.id

WHERE (NOT COALESCE(@has_search::boolean, false)
    OR CONCAT_WS(
               ' ',
               a.tracking_number,
               a.type,
               a.status,
               pmc.first_name, pmc.last_name, pmc.email_address, pmc.phone_number, ct.code, ct.label
       ) ILIKE '%' || @search::text || '%'
    )
  AND (
    (NOT COALESCE(@has_status::boolean, false)
        OR (
         a.status = @status
         ))
    )
  AND (@start_date::timestamp = '0001-01-01 00:00:00' OR c.created_at >= @start_date::timestamp)
  AND (@end_date::timestamp = '0001-01-01 00:00:00' OR c.created_at <= @end_date::timestamp)
GROUP BY c.id,
         c.created_at,
         c.updated_at,
         c.organization_name,
         c.organization_email,
         a.id,
         a.tracking_number,
         a.status,
         a.created_at,
         ct.id,
         ct.code,
         ct.label,
         pmc.id,
         pmc.first_name,
         pmc.last_name,
         pmc.email_address,
         pmc.phone_number,
         pmc.submission_type;

-- name: UpdateComplaintDecisionFileName :exec
UPDATE complaints
SET decision_filename = $2
WHERE id = $1;






