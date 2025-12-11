-- name: UpsertComplaincePolicy :one
INSERT INTO complaince_policies (complaince_id, policies_available_to_staff, policy_communication_method)
VALUES ($1, $2, $3)
ON CONFLICT (complaince_id) DO UPDATE
    SET policies_available_to_staff = EXCLUDED.policies_available_to_staff,
        policy_communication_method = EXCLUDED.policy_communication_method
RETURNING
    *;

-- name: GetComplaincePolicyByComplainceID :one
    SELECT * FROM complaince_policies where complaince_id = $1;

-- name: GetComplaincePolicyDetailsByPolicyID :many
SELECT * FROM complaince_policy_details where complaince_policy_id = $1;

-- name: DeleteComplaincePolicyDetails :exec
DELETE
FROM complaince_policy_details
WHERE complaince_policy_id = $1;


-- name: AddComplaincePolicyDetail :one
INSERT INTO complaince_policy_details
(complaince_policy_id, policy_title, is_selected, approval_date, review_date, trainings_conducted,filename, attachments)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;