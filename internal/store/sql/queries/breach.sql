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
       b.identifiers_scale,
       b.harms_scale,
       r.name,
       r.email,
       r.street_address,
       r.phone,
       r.village_id,
       ig.dpp_report_filename,
       ig.dpp_comment,
       ig.comment,
       b.created_at,
       b.updated_at
FROM breaches b
         JOIN applications a ON b.application_id = a.id
         JOIN registry r ON b.registry_id = r.id
         LEFT JOIN investigations ig ON b.application_id = ig.application_id
WHERE a.tracking_number = $1;


-- name: GetBreachByApplicationID :one
SELECT b.id,
       a.tracking_number,
       a.status as application_status,
       b.application_id,
       b.registry_id,
       b.identifiers_scale,
       b.harms_scale,
       r.name,
       r.email,
       r.street_address,
       r.phone,
       r.village_id,
       b.report,
       b.created_at,
       b.updated_at
FROM breaches b
         JOIN applications a ON b.application_id = a.id
         LEFT JOIN registry r ON b.registry_id = r.id
WHERE b.application_id = $1;

-- name: UpdateBreachReport :exec
UPDATE breaches
SET report = $2
WHERE id = $1;

-- name: GetBreachReportByTrackingNumber :one
SELECT b.report
FROM breaches b
         JOIN applications a ON b.application_id = a.id
WHERE a.tracking_number = $1;


-- name: UpsertBreachDetails :exec
INSERT INTO breach_details (breach_id,
                            breach_date,
                            data_sources,
                            has_media_coverage,
                            media_coverage_link,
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
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, now(), now())
ON CONFLICT (breach_id)
    DO UPDATE SET breach_date                  = EXCLUDED.breach_date,
                  data_sources                 = EXCLUDED.data_sources,
                  details                      = EXCLUDED.details,
                  has_media_coverage           = EXCLUDED.has_media_coverage,
                  media_coverage_link          = EXCLUDED.media_coverage_link,
                  likely_causes                = EXCLUDED.likely_causes,
                  affected_data_subjects_count = EXCLUDED.affected_data_subjects_count,
                  individuals_aware            = EXCLUDED.individuals_aware,
                  awareness_method             = EXCLUDED.awareness_method,
                  awareness_details            = EXCLUDED.awareness_details,
                  individuals_complained       = EXCLUDED.individuals_complained,
                  complaint_details            = EXCLUDED.complaint_details,
                  reported_to_authorities      = EXCLUDED.reported_to_authorities,
                  updated_at                   = now();


-- name: DeleteBreachDataCollectionsByBreachID :exec
DELETE
FROM breach_data_collections
WHERE breach_id = $1;

-- name: CreateBreachDataCollection :exec
INSERT INTO breach_data_collections (breach_id,
                                     data_collection_id,
                                     name,
                                     options,
                                     other_data_category,
                                     created_at,
                                     updated_at)
VALUES ($1, $2, $3, $4, $5, now(), now());


-- name: GetBreachDataCollectionsByBreachID :many
SELECT id,
       breach_id,
       data_collection_id,
       name,
       options,
       other_data_category,
       created_at,
       updated_at
FROM breach_data_collections
WHERE breach_id = $1
ORDER BY created_at ASC;

-- name: GetBreachDetailsByTrackingNumber :one
SELECT bd.*
FROM breach_details bd
         JOIN breaches b ON bd.breach_id = b.id
         JOIN applications a ON b.application_id = a.id
WHERE a.tracking_number = $1;


-- name: GetBreachDetailsByApplicationId :one
SELECT bd.*
FROM breach_details bd
         JOIN breaches b ON bd.breach_id = b.id
WHERE b.application_id = $1;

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
       ctype.description AS consequence_type_description,
       ctype.type        AS consequence_type_type,
       bc.notes,
       bc.created_at,
       bc.updated_at
FROM breach_consequences bc
         JOIN breach_consequence_types ctype ON bc.consequence_type_id = ctype.id
         JOIN breaches br ON br.id = bc.breach_id
         JOIN applications a ON a.id = br.application_id
WHERE a.tracking_number = $1
ORDER BY bc.created_at;

-- name: CreateBreachPotentialHarm :one
INSERT INTO breach_potential_harms (breach_id, harm_id, scale, submitted_by_first_name, submitted_by_last_name,
                                    created_at)
VALUES ($1, $2, $3, $4, $5, now())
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

-- name: UpdateBreachGravityById :one
UPDATE breaches
SET identifiers_scale =$2,
    harms_scale= COALESCE(
            (SELECT AVG(bh.scale)
             FROM breach_potential_harms bh
             WHERE bh.breach_id = breaches.id),
            0
                 )
WHERE breaches.id = $1
RETURNING *;

-- name: GetPotentialHarms :many
SELECT *
FROM potential_harms
ORDER BY created_at;

-- name: GetPotentialHarmById :one
SELECT *
FROM potential_harms
WHERE id = $1;

-- name: GetBreachConsequenceTypes :many
SELECT *
FROM breach_consequence_types
ORDER BY created_at;


-- name: GetBreachConsequenceTypeById :one
SELECT *
FROM breach_consequence_types
WHERE id = $1;

-- name: ListBreaches :many
SELECT b.*,
       r.name,
       r.email,
       r.street_address,
       r.phone,
       r.village_id,
       a.id                           AS application_id,
       get_application_handlers(a.id) AS handlers,
       a.tracking_number,
       a.status                       AS application_status,
       a.created_at                   AS application_created_at,
       a.updated_at                   AS application_updated_at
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
  AND (a.status != 'DRAFT' AND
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
  AND (a.status != 'DRAFT' AND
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

-- name: ListBreachesUnderInvestigation :many
SELECT b.*,
       r.name,
       r.email,
       r.street_address,
       r.phone,
       r.village_id,
       a.id                           AS application_id,
       get_application_handlers(a.id) AS handlers,
       a.tracking_number,
       ig.comment,
       ig.dpp_comment,
       ig.dpp_report_filename,
       a.status                       AS application_status,
       a.created_at                   AS application_created_at,
       a.updated_at                   AS application_updated_at
FROM breaches b
         JOIN investigations ig ON ig.application_id = b.application_id
         JOIN applications a ON a.id = b.application_id
         JOIN registry r ON b.registry_id = r.id

WHERE (NOT COALESCE(@has_search::boolean, false)
    OR CONCAT_WS(
               ' ',
               a.tracking_number,
               r.name, r.email, r.street_address, r.phone
       ) ILIKE '%' || @search::text || '%'
    )
  AND (a.status != 'DRAFT' AND
       (NOT COALESCE(@has_status::boolean, false)
           OR (
            a.status = @status
            ))
    )
  AND (@start_date::timestamp = '0001-01-01 00:00:00' OR b.created_at >= @start_date::timestamp)
  AND (@end_date::timestamp = '0001-01-01 00:00:00' OR b.created_at <= @end_date::timestamp)
ORDER BY a.created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountBreachesUnderInvestigation :one
SELECT COUNT(*) AS total
FROM breaches b
         JOIN investigations ig ON ig.application_id = b.application_id
         JOIN applications a ON a.id = b.application_id
         JOIN registry r ON b.registry_id = r.id
WHERE (NOT COALESCE(@has_search::boolean, false)
    OR CONCAT_WS(
               ' ',
               a.tracking_number,
               r.name, r.email, r.street_address, r.phone
       ) ILIKE '%' || @search::text || '%'
    )
  AND (a.status != 'DRAFT' AND
       (NOT COALESCE(@has_status::boolean, false)
           OR (
            a.status = @status
            ))
    )

  AND (@start_date::timestamp = '0001-01-01 00:00:00' OR b.created_at >= @start_date::timestamp)
  AND (@end_date::timestamp = '0001-01-01 00:00:00' OR b.created_at <= @end_date::timestamp);
