-- name: CreateAdequacyAssessmentSection :one
INSERT INTO adequacy_assessment_sections (name,
                                          description,
                                          status)
VALUES (UPPER($1),
        $2,
        COALESCE($3, 'ACTIVE'))
ON CONFLICT (name) DO UPDATE
    SET description = EXCLUDED.description,
        status      = COALESCE(EXCLUDED.status, 'ACTIVE')
RETURNING *;

-- name: GetAdequacyAssessmentSectionById :one
SELECT id,
       description,
       status,
       created_at,
       updated_at
FROM adequacy_assessment_sections
WHERE id = $1;

-- name: ListAdequacyAssessmentSections :many
SELECT id,
       description,
       status,
       created_at,
       updated_at
FROM adequacy_assessment_sections
WHERE (
    $1::text = '' OR
    description ILIKE '%' || $1::text || '%'
    )
  AND (
    $2::text = '' OR
    status = $2::text
    )
ORDER BY created_at DESC;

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

-- name: DeleteAdequacyAssessmentComplianceRequirement :exec
    DELETE FROM adequacy_assessment_compliance_requirement WHERE adequacy_assessment_id = $1;

-- name: CreateAdequacyAssessmentComplianceRequirement :one
INSERT INTO adequacy_assessment_compliance_requirement(adequacy_assessment_id,
                                                       section_id,
                                                       applicable_section_ugandan_law,
                                                       applicable_section_target_country_law,
                                                       detailed_compliance_analysis)
VALUES ($1, $2,
        $3, $4,
        $5)
RETURNING *;

-- name: GetAdequacyAssessmentByTrackingNumber :one
SELECT dpia.*,
       a.tracking_number,
       a.status as application_status
FROM adequacy_assessment dpia
         JOIN applications a ON dpia.application_id = a.id
WHERE a.tracking_number = $1;

-- name: UpsertAdequacyAssessment :one
INSERT INTO adequacy_assessment (application_id,
                                               registry_id,
                                               created_at, updated_at)
VALUES ($1, $2, now(), now())
ON CONFLICT (application_id) DO UPDATE
    SET updated_at                       = now()
RETURNING *;