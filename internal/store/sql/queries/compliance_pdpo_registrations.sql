-- name: UpsertCompliancePdpoRegistration :one
INSERT INTO compliance_pdpo_registration (compliance_id, start_date, expiry_date)
VALUES ($1, $2, $3)
ON CONFLICT (compliance_id) DO UPDATE
    SET start_date   = EXCLUDED.start_date,
        expiry_date  = EXCLUDED.expiry_date
RETURNING
    *;

-- name: GetCompliancePdpoRegistrationByComplianceID :one
SELECT * FROM compliance_pdpo_registration WHERE compliance_id=$1;