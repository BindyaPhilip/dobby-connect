-- name: UpsertBreach :one
INSERT INTO breaches (application_id,
                      registry_id,
                      created_at,
                      updated_at)
VALUES ($1, $2,
        now(), now())
ON CONFLICT (application_id)
    DO UPDATE SET updated_at = now()
RETURNING *;


-- name: GetBreachByTrackingNumber :one
SELECT b.id,
       a.tracking_number,
       a.status as application_status,
       b.application_id,
       b.registry_id,
       r.name,
       r.email,
       r.street_address,
       r.phone,
       r.village_id,
       b.created_at,
       b.updated_at
FROM breaches b
         JOIN applications a ON b.application_id = a.id
         JOIN registry r ON b.registry_id = r.id
WHERE a.tracking_number = $1;


-- name: GetBreachByApplicationID :one
SELECT b.id,
       a.tracking_number,
       a.status as application_status,
       b.application_id,
       b.registry_id,
       r.name,
       r.email,
       r.street_address,
       r.phone,
       r.village_id,
       b.created_at,
       b.updated_at
FROM breaches b
         JOIN applications a ON b.application_id = a.id
         LEFT JOIN registry r ON b.registry_id = r.id
WHERE b.application_id = $1;


-- name: UpsertBreachDetails :exec
INSERT INTO breach_details (breach_id,
                            breach_date,
                            details,
                            likely_causes,
                            affected_data_subjects_count,
                            individuals_aware,
                            awareness_method,
                            awareness_details,
                            individuals_complained,
                            complaint_details,
                            reported_to_authorities,
                            created_at,
                            updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, now(), now())
ON CONFLICT (breach_id)
    DO UPDATE SET breach_date                  = EXCLUDED.breach_date,
                  details                      = EXCLUDED.details,
                  likely_causes                = EXCLUDED.likely_causes,
                  affected_data_subjects_count = EXCLUDED.affected_data_subjects_count,
                  individuals_aware            = EXCLUDED.individuals_aware,
                  awareness_method             = EXCLUDED.awareness_method,
                  awareness_details            = EXCLUDED.awareness_details,
                  individuals_complained       = EXCLUDED.individuals_complained,
                  complaint_details            = EXCLUDED.complaint_details,
                  reported_to_authorities      = EXCLUDED.reported_to_authorities,
                  updated_at                   = now();


-- name: DeleteBreachDataSubjectsByBreachID :exec
DELETE
FROM breach_data_subjects
WHERE breach_id = $1;

-- name: DeleteBreachDataCollectionsByBreachID :exec
DELETE
FROM breach_data_collections
WHERE breach_id = $1;


-- name: CreateBreachDataSubject :exec
INSERT INTO breach_data_subjects (breach_id,
                                  data_collection_id,
                                  name,
                                  options,
                                  created_at,
                                  updated_at)
VALUES ($1, $2, $3, $4, now(), now());


-- name: CreateBreachDataCollection :exec
INSERT INTO breach_data_collections (breach_id,
                                     data_collection_id,
                                     name,
                                     options,
                                     created_at,
                                     updated_at)
VALUES ($1, $2, $3, $4, now(), now());


-- name: GetBreachDataSubjectsByBreachID :many
SELECT id,
       breach_id,
       data_collection_id,
       name,
       options,
       created_at,
       updated_at
FROM breach_data_subjects
WHERE breach_id = $1
ORDER BY created_at ASC;

-- name: GetBreachDataCollectionsByBreachID :many
SELECT id,
       breach_id,
       data_collection_id,
       name,
       options,
       created_at,
       updated_at
FROM breach_data_collections
WHERE breach_id = $1
ORDER BY created_at ASC;

-- name: GetBreachDetailsForTrackingNumber :one
SELECT id,
       breach_id,
       breach_date,
       details,
       likely_causes,
       affected_data_subjects_count,
       individuals_aware,
       awareness_method,
       awareness_details,
       individuals_complained,
       complaint_details,
       reported_to_authorities,
       created_at,
       updated_at
FROM breach_details
WHERE breach_id = $1;

-- name: UpsertContainmentRecovery :exec
INSERT INTO containment_recovery (breach_id,
                                  measures_before_breach,
                                  preventive_measures,
                                  remedial_actions,
                                  minimized_effect_taken,
                                  minimized_effect_details,
                                  data_recovered,
                                  data_recovery_details,
                                  created_at,
                                  updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, now(), now())
ON CONFLICT (breach_id) DO UPDATE
    SET measures_before_breach   = EXCLUDED.measures_before_breach,
        preventive_measures      = EXCLUDED.preventive_measures,
        remedial_actions         = EXCLUDED.remedial_actions,
        minimized_effect_taken   = EXCLUDED.minimized_effect_taken,
        minimized_effect_details = EXCLUDED.minimized_effect_details,
        data_recovered           = EXCLUDED.data_recovered,
        data_recovery_details    = EXCLUDED.data_recovery_details,
        updated_at               = now();


-- name: GetContainmentRecoveryByBreachID :one
SELECT *
FROM containment_recovery
WHERE breach_id = $1;

-- name: GetContainmentRecoveryByTrackingNumber :one
SELECT *
FROM containment_recovery cr
         JOIN breaches b ON cr.breach_id = b.id
         JOIN applications a ON b.application_id = a.id
WHERE a.tracking_number = $1;

-- name: GetConsequenceScales :many
SELECT id,
       value,
       name,
       description,
       created_at
FROM breach_consequence_scales
ORDER BY value ASC;


-- name: CreateBreachConsequence :one
INSERT INTO breach_consequences (breach_id, consequence_type_id, notes)
VALUES ($1, $2, $3)
returning *;


-- name: DeleteBreachConsequence :exec
DELETE
FROM breach_consequences
WHERE breach_id = $1;

-- name: GetBreachConsequencesByTrackingNumber :many
SELECT bc.id,
       bc.breach_id,
       bc.consequence_type_id,
       ctype.name         AS consequence_type_name,
       ctype.description  AS consequence_type_description,
       bc.scale_id,
       cscale.value       AS scale_value,
       cscale.name        AS scale_name,
       cscale.description AS scale_description,
       bc.notes,
       bc.created_at,
       bc.updated_at
FROM breach_consequences bc
         JOIN breach_consequence_types ctype ON bc.consequence_type_id = ctype.id
         JOIN breach_consequence_scales cscale ON bc.scale_id = cscale.id
         JOIN breaches br ON br.id = bc.breach_id
         JOIN applications a ON a.id = br.application_id
WHERE a.tracking_number = $1
ORDER BY bc.created_at;

-- name: CreateBreachPotentialHarm :one
INSERT INTO breach_potential_harms (breach_id, harm_id, submitted_by_first_name, submitted_by_last_name, created_at)
VALUES ($1, $2, $3, $4, now())
RETURNING *;


-- name: DeleteBreachPotentialHarm :exec
DELETE
FROM breach_potential_harms
WHERE breach_id = $1;

-- name: GetBreachPotentialHarmsWithDetailsByBreachID :many
SELECT bph.harm_id,
       ph.name        AS harm_name,
       ph.description AS harm_description,
       bph.submitted_by_first_name,
       bph.submitted_by_last_name,
       bph.created_at
FROM breach_potential_harms bph
         JOIN potential_harms ph ON ph.id = bph.harm_id
WHERE bph.breach_id = $1
ORDER BY bph.created_at ASC;

-- name: GetBreachPotentialHarmsByTrackingNumber :many
SELECT bph.harm_id,
       ph.name        AS harm_name,
       ph.description AS harm_description,
       bph.submitted_by_first_name,
       bph.submitted_by_last_name,
       bph.created_at
FROM breach_potential_harms bph
         JOIN potential_harms ph ON ph.id = bph.harm_id
         JOIN breaches b ON bph.breach_id = b.id
         JOIN applications a ON b.application_id = a.id
WHERE a.tracking_number = $1;


-- name: UpsertBreachAttachment :exec
INSERT INTO breach_attachments (breach_id, key, file_name)
VALUES ($1, $2, $3)
ON CONFLICT (breach_id, key) DO UPDATE
    SET file_name  = EXCLUDED.file_name,
        updated_at = NOW();

-- name: GetBreachAttachmentsByBreachID :many
SELECT id,
       breach_id,
       key,
       file_name,
       created_at,
       updated_at
FROM breach_attachments
WHERE breach_id = $1
ORDER BY created_at ASC;

-- name: GetPotentialHarms :many
SELECT id,
       name,
       description,
       created_at
FROM potential_harms
ORDER BY created_at ASC;

-- name: GetBreachConsequenceTypes :many
SELECT id,
       name,
       description,
       created_at
FROM breach_consequence_types
ORDER BY created_at ASC;


-- name: ListBreaches :many
SELECT b.*,
       r.name,
       r.email,
       r.street_address,
       r.phone,
       r.village_id,
       a.id         AS application_id,
       ARRAY_AGG(DISTINCT ac.name) FILTER (WHERE ac.name IS NOT NULL) AS handlers,
       a.tracking_number,
       a.status     AS application_status,
       a.created_at AS application_created_at,
       a.updated_at AS application_updated_at
FROM breaches b
         JOIN applications a ON a.id = b.application_id
         JOIN registry r ON b.registry_id = r.id
         LEFT JOIN application_task_queue atq ON atq.application_id = br.application_id
         LEFT JOIN auth.user_profiles ac ON ac.user_id = atq.to_user_id
WHERE (NOT COALESCE(@has_search::boolean, false)
    OR CONCAT_WS(
               ' ',
               a.tracking_number,
               r.name, r.email, r.street_address, r.phone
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
  AND (@start_date::timestamp = '0001-01-01 00:00:00' OR b.created_at >= @start_date::timestamp)
  AND (@end_date::timestamp = '0001-01-01 00:00:00' OR b.created_at <= @end_date::timestamp)
GROUP BY
    b.id,  -- Include primary key from breaches table
    r.id,
    r.name,
    r.email,
    r.street_address,
    r.phone,
    r.village_id,
    r.created_at,
    a.id,
    a.tracking_number,
    a.status,
    a.created_at,
    a.updated_at
ORDER BY r.created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountBreaches :one
SELECT COUNT(*) AS total
FROM breaches b
         JOIN applications a ON a.id = b.application_id
         JOIN registry r ON b.registry_id = r.id
WHERE (NOT COALESCE(@has_search::boolean, false)
    OR CONCAT_WS(
               ' ',
               a.tracking_number,
               r.name, r.email, r.street_address, r.phone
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
  AND (@start_date::timestamp = '0001-01-01 00:00:00' OR b.created_at >= @start_date::timestamp)
  AND (@end_date::timestamp = '0001-01-01 00:00:00' OR b.created_at <= @end_date::timestamp)
GROUP BY
    b.id,  -- Include primary key from breaches table
    r.id,
    r.name,
    r.email,
    r.street_address,
    r.phone,
    r.village_id,
    r.created_at,
    a.id,
    a.tracking_number,
    a.status,
    a.created_at,
    a.updated_at;
