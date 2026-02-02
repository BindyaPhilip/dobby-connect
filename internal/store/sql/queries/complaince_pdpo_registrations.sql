-- name: UpsertCompliancePdpoRegistration :one
INSERT INTO compliance_pdpo_registration (compliance_id, start_date, expiry_date, changes_made)
VALUES ($1, $2, $3, $4)
ON CONFLICT (compliance_id) DO UPDATE
    SET start_date   = EXCLUDED.start_date,
        expiry_date  = EXCLUDED.expiry_date,
        changes_made = EXCLUDED.changes_made
RETURNING
    *;

-- name: GetCompliancePdpoRegistrationByComplianceID :one
SELECT * FROM compliance_pdpo_registration WHERE compliance_id=$1;