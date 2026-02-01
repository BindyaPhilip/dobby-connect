-- name: UpsertCompliancePolicy :one
INSERT INTO compliance_policies (compliance_id, policies_available_to_staff, policy_communication_method)
VALUES ($1, $2, $3)
ON CONFLICT (compliance_id) DO UPDATE
    SET policies_available_to_staff = EXCLUDED.policies_available_to_staff,
        policy_communication_method = EXCLUDED.policy_communication_method
RETURNING
    *;

-- name: GetCompliancePolicyByComplianceID :one
    SELECT * FROM compliance_policies where compliance_id = $1;

-- name: GetCompliancePolicyDetailsByPolicyID :many
SELECT * FROM compliance_policy_details where compliance_policy_id = $1;

-- name: DeleteCompliancePolicyDetails :exec
DELETE
FROM compliance_policy_details
WHERE compliance_policy_id = $1;


-- name: AddCompliancePolicyDetail :one
INSERT INTO compliance_policy_details
(compliance_policy_id, policy_title, is_selected, approval_date, review_date, trainings_conducted,filename, attachments)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;