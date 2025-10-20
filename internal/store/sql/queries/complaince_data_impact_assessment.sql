-- Compliance Impact Assessments
-- name: UpsertImpactAssessment :one
INSERT INTO complaince_impact_assessments (complaince_id, conducted_assessments, key_findings_recommendations,
                                           implemented_measures)
VALUES ($1, $2, $3, $4)
ON CONFLICT (complaince_id)
    DO UPDATE SET conducted_assessments        = EXCLUDED.conducted_assessments,
                  key_findings_recommendations = EXCLUDED.key_findings_recommendations,
                  implemented_measures         = EXCLUDED.implemented_measures,
                  updated_at                   = CURRENT_TIMESTAMP
RETURNING *;

-- name: GetImpactAssessmentByComplianceID :one
SELECT *
FROM complaince_impact_assessments
WHERE complaince_id = $1;

-- name: GetImpactAssessmentByID :one
SELECT *
FROM complaince_impact_assessments
WHERE id = $1;

-- name: DeleteImpactAssessment :exec
DELETE
FROM complaince_impact_assessments
WHERE id = $1;

-- name: DeleteImpactAssessmentByComplianceID :exec
DELETE
FROM complaince_impact_assessments
WHERE complaince_id = $1;

-- Impact Assessment Details
-- name: AddImpactAssessmentDetail :one
INSERT INTO complaince_impact_assessment_details (assessment_id, data_activity,
                                                  assessment_conclusion_date, assessment_document_path)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetImpactAssessmentDetailsByAssessmentID :many
SELECT *
FROM complaince_impact_assessment_details
WHERE assessment_id = $1;

-- name: GetImpactAssessmentDetailByID :one
SELECT *
FROM complaince_impact_assessment_details
WHERE id = $1;

-- name: DeleteImpactAssessmentDetail :exec
DELETE
FROM complaince_impact_assessment_details
WHERE id = $1;

-- name: DeleteAllImpactAssessmentDetails :exec
DELETE
FROM complaince_impact_assessment_details
WHERE assessment_id = $1;