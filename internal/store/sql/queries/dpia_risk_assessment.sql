-- name: CreateDpiaRiskAssessmentMatrix :one
INSERT INTO dpia_risk_assessment_matrix (dpia_id,
                                         risk_id,
                                         likely_hood,
                                         severity,
                                         overall)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetDpiaRiskAssessmentMatrixByDpiaID :many
SELECT dram.*,dr.name,dr.description
FROM dpia_risk_assessment_matrix dram
JOIN dpia_risks dr on dram.risk_id = dr.id
WHERE dram.dpia_id = $1;


-- name: DeleteDpiaRiskAssessmentMatrixByDpiaID :exec
DELETE
FROM dpia_risk_assessment_matrix
WHERE dpia_id = $1;

-- name: CreateDpiaRiskMitigationMeasure :one
INSERT INTO dpia_risk_mitigation_measures (dpia_id,
                                           risk_reference,
                                           mitigation_control,
                                           residual_risk,
                                           effect,
                                         status)
VALUES ($1, $2, $3, $4, $5, $6)
RETURNING *;

-- name: GetDpiaRiskMitigationMeasuresByDpiaID :many
SELECT *
FROM dpia_risk_mitigation_measures
WHERE dpia_id = $1;


-- name: DeleteDpiaRiskMitigationMeasureByDpiaID :exec
DELETE
FROM dpia_risk_mitigation_measures
WHERE dpia_id = $1;

-- name: DeleteDpiaRiskAssessmentActionPlanByDpiaID :exec
DELETE
FROM dpia_risk_assessment_action_plan_and_progress
WHERE dpia_id = $1;

-- name: CreateDpiaRiskAssessmentConsultation :one
INSERT INTO dpia_risk_assessment_consultations (dpia_id,
                                                type,
                                                people_involved,
                                                advice_summary,
                                                signoff_date)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;


-- name: GetDpiaRiskAssessmentConsultationByDpiaID :many
SELECT *
FROM dpia_risk_assessment_consultations
WHERE dpia_id = $1;

-- name: DeleteDpiaRiskAssessmentConsultationByDpiaID :exec
DELETE FROM dpia_risk_assessment_consultations
WHERE dpia_id = $1;

-- name: CreateDpiaRiskAssessmentActionPlanAndProgress :one
INSERT INTO dpia_risk_assessment_action_plan_and_progress (dpia_id,
                                                           action,
                                                           date,
                                                           responsible,
                                                           status)
VALUES ($1, $2, $3, $4, COALESCE($5,'NOT_STARTED'))
RETURNING *;

-- name: GetDpiaRiskAssessmentActionPlanAndProgressByDpiaID :many
SELECT *
FROM dpia_risk_assessment_action_plan_and_progress
WHERE dpia_id = $1;

-- name: CreateDpiaRiskAssessmentSignOffAndRecordOutcome :one
INSERT INTO dpia_sign_off_and_record_outcomes (dpia_id,
                                               measures_approved_by,
                                               measures_approved_at,
                                               measures_approved_notes,
                                               residual_risks_approved_by,
                                               residual_risks_approved_at,
                                               residual_risks_approved_notes,
                                               dpo_advice_provided_at,
                                               dpo_advice_provided_notes,
                                               dpo_advice_summary,
                                               dpia_reviewed_by,
                                               dpia_reviewed_at,
                                               dpia_reviewed_notes)
VALUES ($1, $2, $3,
        $4, $5, $6,
        $7, $8, $9,
        $10, $11, $12, $13)
RETURNING *;

-- name: UpsertDpiaSignOffAndRecordOutcome :one
INSERT INTO dpia_sign_off_and_record_outcomes (dpia_id,
                                               measures_approved_by,
                                               measures_approved_at,
                                               measures_approved_notes,
                                               residual_risks_approved_by,
                                               residual_risks_approved_at,
                                               residual_risks_approved_notes,
                                               dpo_advice_provided_at,
                                               dpo_advice_provided_notes,
                                               dpo_advice_summary,
                                               dpia_reviewed_by,
                                               dpia_reviewed_at,
                                               dpia_reviewed_notes,
                                               created_at,
                                               updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9,
        $10, $11, $12, $13,
        now(), now())
ON CONFLICT (dpia_id) DO UPDATE
    SET measures_approved_by          = excluded.measures_approved_by,
        measures_approved_at          = excluded.measures_approved_at,
        measures_approved_notes       = excluded.measures_approved_notes,
        residual_risks_approved_by    = excluded.residual_risks_approved_by,
        residual_risks_approved_at    = excluded.residual_risks_approved_at,
        residual_risks_approved_notes = excluded.residual_risks_approved_notes,
        dpo_advice_provided_at        = excluded.dpo_advice_provided_at,
        dpo_advice_provided_notes     = excluded.dpo_advice_provided_notes,
        dpo_advice_summary            = excluded.dpo_advice_summary,
        dpia_reviewed_by              = excluded.dpia_reviewed_by,
        dpia_reviewed_at              = excluded.dpia_reviewed_at,
        dpia_reviewed_notes           = excluded.dpia_reviewed_notes,
        updated_at                    = now()
RETURNING *;


-- name: GetDpiaSignOffAndRecordOutcomeByDpiaID :one
SELECT *
FROM dpia_sign_off_and_record_outcomes WHERE dpia_id = $1;
