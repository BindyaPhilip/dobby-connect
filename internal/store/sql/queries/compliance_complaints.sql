-- Complaints Management
-- name: UpsertComplianceComplaint :one
INSERT INTO compliance_complaints (compliance_id, received_complaints, common_complaint_description,
                                   preventive_measures)
VALUES ($1, $2, $3, $4)
ON CONFLICT (compliance_id) DO UPDATE
    SET received_complaints          = EXCLUDED.received_complaints,
        common_complaint_description = EXCLUDED.common_complaint_description,
        preventive_measures          = EXCLUDED.preventive_measures
RETURNING
    *;

-- name: GetComplaintByComplianceID :one
SELECT *
FROM compliance_complaints
WHERE compliance_id = $1;

-- name: GetComplaintByID :one
SELECT *
FROM compliance_complaints
WHERE id = $1;

-- Complaint Details
-- name: AddComplaintDetail :one
INSERT INTO compliance_complaint_details (complaints_id, nature_of_complaint, total_complaints, resolved_count,
                                          pending_count)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetComplaintDetailsByComplaintID :many
SELECT *
FROM compliance_complaint_details
WHERE complaints_id = $1;


-- name: DeleteAllComplaintDetails :exec
DELETE
FROM compliance_complaint_details
WHERE complaints_id = $1;

-- Combined queries for complete complaint data
-- name: GetCompleteComplaintData :many
SELECT cc.*,
       ccd.nature_of_complaint,
       ccd.total_complaints,
       ccd.resolved_count,
       ccd.pending_count
FROM compliance_complaints cc
         LEFT JOIN compliance_complaint_details ccd ON cc.id = ccd.complaints_id
WHERE cc.compliance_id = $1;