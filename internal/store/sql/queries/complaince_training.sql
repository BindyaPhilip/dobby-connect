-- name: GetTrainingAwarenessByComplianceID :one
SELECT *
FROM compliance_training_awareness
WHERE compliance_id = $1;

-- name: UpsertTrainingAwareness :one
INSERT INTO compliance_training_awareness (compliance_id, privacy_day_report, privacy_day_report_filename)
VALUES ($1, $2, $3)
ON CONFLICT (compliance_id) DO UPDATE
    SET privacy_day_report          = EXCLUDED.privacy_day_report,
        privacy_day_report_filename = EXCLUDED.privacy_day_report_filename
RETURNING
    *;

-- DPO Trainings Attended
-- name: AddDPOTrainingAttended :one
INSERT INTO dpo_trainings_attended (training_awareness_id, training_title, conducted_by, training_date, evidence_path)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetDPOTrainingsByTrainingAwarenessID :many
SELECT *
FROM dpo_trainings_attended
WHERE training_awareness_id = $1;



-- Staff Trainings Conducted
-- name: AddStaffTrainingConducted :one
INSERT INTO staff_trainings_conducted (training_awareness_id, department, total_staff_to_train,
                                       staff_completed_training, evidence_path)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetStaffTrainingsConductedByTrainingAwarenessID :many
SELECT *
FROM staff_trainings_conducted
WHERE training_awareness_id = $1;


-- Third Party Trainings
-- name: AddThirdPartyTraining :one
INSERT INTO third_party_trainings (training_awareness_id, third_party_name, total_to_train,
                                   completed_training, evidence_path)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetThirdPartyTrainingsByTrainingAwarenessID :many
SELECT *
FROM third_party_trainings
WHERE training_awareness_id = $1;

-- Bulk operations for related records
-- name: DeleteDPOTrainingsAttendedByTrainingAwarenessID :exec
DELETE
FROM dpo_trainings_attended
WHERE training_awareness_id = $1;

-- name: DeleteStaffTrainingsConductedByTrainingAwarenessID :exec
DELETE
FROM staff_trainings_conducted
WHERE training_awareness_id = $1;

-- name: DeleteThirdPartyTrainingsConductedByTrainingAwarenessID :exec
DELETE
FROM third_party_trainings
WHERE training_awareness_id = $1;