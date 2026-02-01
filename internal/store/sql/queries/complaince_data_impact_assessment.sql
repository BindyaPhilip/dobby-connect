-- Compliance Impact Assessments
-- name: UpsertImpactAssessment :one
INSERT INTO compliance_impact_assessments (compliance_id, conducted_assessments, key_findings_recommendations,
                                           implemented_measures)
VALUES ($1, $2, $3, $4)
ON CONFLICT (compliance_id)
    DO UPDATE SET conducted_assessments        = EXCLUDED.conducted_assessments,
                  key_findings_recommendations = EXCLUDED.key_findings_recommendations,
                  implemented_measures         = EXCLUDED.implemented_measures
RETURNING *;

-- name: GetImpactAssessmentByComplianceID :one
SELECT *
FROM compliance_impact_assessments
WHERE compliance_id = $1;

-- name: GetImpactAssessmentByID :one
SELECT *
FROM compliance_impact_assessments
WHERE id = $1;

-- name: DeleteImpactAssessment :exec
DELETE
FROM compliance_impact_assessments
WHERE id = $1;

-- name: DeleteImpactAssessmentByComplianceID :exec
DELETE
FROM compliance_impact_assessments
WHERE compliance_id = $1;

-- Impact Assessment Details
-- name: AddImpactAssessmentDetail :one
INSERT INTO compliance_impact_assessment_details (assessment_id, data_activity,
                                                  assessment_conclusion_date, assessment_document_path)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: GetImpactAssessmentDetailsByAssessmentID :many
SELECT *
FROM compliance_impact_assessment_details
WHERE assessment_id = $1;

-- name: GetImpactAssessmentDetailByID :one
SELECT *
FROM compliance_impact_assessment_details
WHERE id = $1;

-- name: DeleteImpactAssessmentDetail :exec
DELETE
FROM compliance_impact_assessment_details
WHERE id = $1;

-- name: DeleteAllImpactAssessmentDetails :exec
DELETE
FROM compliance_impact_assessment_details
WHERE assessment_id = $1;