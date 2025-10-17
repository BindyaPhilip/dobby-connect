-- Complaints Management
-- name: UpsertComplianceComplaint :one
INSERT INTO complaince_complaints (complaince_id, received_complaints, common_complaint_description,
                                   preventive_measures)
VALUES ($1, $2, $3, $4)
ON CONFLICT (complaince_id) DO UPDATE
    SET received_complaints          = EXCLUDED.received_complaints,
        common_complaint_description = EXCLUDED.common_complaint_description,
        preventive_measures          = EXCLUDED.preventive_measures
RETURNING
    *;

-- name: GetComplianceComplaintByComplianceID :one
SELECT *
FROM complaince_complaints
WHERE complaince_id = $1;

-- name: GetComplianceComplaintByID :one
SELECT *
FROM complaince_complaints
WHERE id = $1;

-- Complaint Details
-- name: AddComplaintDetail :one
INSERT INTO complaince_complaint_details (complaints_id, nature_of_complaint, total_complaints, resolved_count,
                                          pending_count)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetComplaintDetailsByComplaintID :many
SELECT *
FROM complaince_complaint_details
WHERE complaints_id = $1;


-- name: DeleteAllComplaintDetails :exec
DELETE
FROM complaince_complaint_details
WHERE complaints_id = $1;

-- Combined queries for complete complaint data
-- name: GetCompleteComplaintData :many
SELECT cc.*,
       ccd.nature_of_complaint,
       ccd.total_complaints,
       ccd.resolved_count,
       ccd.pending_count
FROM complaince_complaints cc
         LEFT JOIN complaince_complaint_details ccd ON cc.id = ccd.complaints_id
WHERE cc.complaince_id = $1;