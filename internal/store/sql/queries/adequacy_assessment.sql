-- name: CreateAdequacyAssessmentSection :one
INSERT INTO adequacy_assessment_sections (position,
                                          description,
                                          status)
VALUES ($1,
        $2,
        COALESCE($3, 'ACTIVE'))
ON CONFLICT (description) DO UPDATE
    SET description = EXCLUDED.description,
        status      = COALESCE(EXCLUDED.status, 'ACTIVE')
RETURNING *;

-- name: GetAdequacyAssessmentSectionById :one
SELECT *
FROM adequacy_assessment_sections
WHERE id = $1;

-- name: ListAdequacyAssessmentSections :many
SELECT *
FROM adequacy_assessment_sections
WHERE (
    $1::text = '' OR
    description ILIKE '%' || $1::text || '%'
    )
  AND (
    $2::text = '' OR
    status = $2::text
    )
ORDER BY position;

-- name: DeleteAdequacyAssessmentSectionById :exec
DELETE
FROM adequacy_assessment_sections
WHERE id = $1;

-- name: UpdateAdequacyAssessmentSectionById :one
UPDATE adequacy_assessment_sections
SET description = $2,
    status      = $3,
    updated_at  = NOW()
WHERE id = $1
returning *;

-- name: CreateAdequacyAssessment :one
INSERT INTO adequacy_assessment (application_id, registry_id,
                                 created_at,
                                 updated_at)
VALUES ($1, $2, now(), now())
RETURNING *;

-- name: UpsertAdequacyAssessmentDueDiligence :one
insert into adequacy_assessment_due_diligence (adequacy_assessment_id, is_registered,
                                               has_reviewed_document_policies,
                                               has_investigated_media_reports,
                                               has_certifications, created_at, updated_at)
values ($1, $2, $3,
        $4, $5, now(), now())
ON CONFLICT (adequacy_assessment_id) DO UPDATE
    SET is_registered                  = excluded.is_registered,
        has_reviewed_document_policies = excluded.has_reviewed_document_policies,
        has_investigated_media_reports = excluded.has_investigated_media_reports,
        has_certifications             = excluded.has_investigated_media_reports
RETURNING *;

-- name: GetAdequacyAssessmentDueDiligenceByTrackingNumber :one
SELECT asdd.*
FROM adequacy_assessment_due_diligence asdd
         JOIN adequacy_assessment ad ON asdd.adequacy_assessment_id = ad.id
         JOIN applications a ON ad.application_id = a.id
WHERE a.tracking_number = $1;

-- name: ListAdequacyAssessmentComplianceRequirementByID :many
SELECT asdd.*, ass.description as section_name, au.name as destination_country
FROM adequacy_assessment_compliance_requirement asdd
         JOIN adequacy_assessment_sections ass ON asdd.section_id = ass.id
         JOIN admin_units au ON asdd.destination_country_id = au.id
WHERE asdd.adequacy_assessment_id = $1;

-- name: DeleteAdequacyAssessmentComplianceRequirement :exec
DELETE
FROM adequacy_assessment_compliance_requirement
WHERE adequacy_assessment_id = $1;


-- name: CreateAdequacyAssessmentComplianceRequirement :one
INSERT INTO adequacy_assessment_compliance_requirement(adequacy_assessment_id,
                                                       section_id,
                                                       destination_country_id,
                                                       foreign_country_law_name,
                                                       reason_for_data_transfer,
                                                       applicable_section_ugandan_law,
                                                       applicable_section_target_country_law,
                                                       analysis)
VALUES ($1, $2,
        $3, $4,
        $5, $6,
        $7, $8)
RETURNING *;

-- name: GetAdequacyAssessmentFullByTrackingNumber :one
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
FROM adequacy_assessment b
         JOIN applications a ON a.id = b.application_id
         JOIN registry r ON b.registry_id = r.id
WHERE a.tracking_number = $1;

-- name: GetAdequacyAssessmentByTrackingNumber :one
SELECT ads.*,
       a.tracking_number,
       a.status as application_status
FROM adequacy_assessment ads
         JOIN applications a ON ads.application_id = a.id
WHERE a.tracking_number = $1;

-- name: UpsertAdequacyAssessment :one
INSERT INTO adequacy_assessment (application_id, registry_id, created_at, updated_at)
VALUES ($1, $2, now(), now())
ON CONFLICT (application_id) DO UPDATE
    SET updated_at = now()
RETURNING *;


-- name: ListAdequacyAssessmentApplications :many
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
FROM adequacy_assessment b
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

-- name: CountAdequacyAssessmentApplications :one
SELECT COUNT(*) AS total
FROM adequacy_assessment b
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


-- name: UpdateAdequacyAssessmentLetter :exec
UPDATE adequacy_assessment
SET letter = $2
WHERE id = $1;

-- name: GetAdequacyAssessmentLetterByTrackingNumber :one
SELECT ad.letter
FROM adequacy_assessment ad
         JOIN applications a ON ad.application_id = a.id
WHERE a.tracking_number = $1;

-- name: UpdateAdequacyAssessmentLetterFileName :exec
UPDATE adequacy_assessment
SET letter_filename = $2
WHERE id = $1;




