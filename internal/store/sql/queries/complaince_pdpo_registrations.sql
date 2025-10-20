-- name: UpsertComplaincePdpoRegistration :one
INSERT INTO complaince_pdpo_registration (complaince_id, start_date, expiry_date, changes_made)
VALUES ($1, $2, $3, $4)
ON CONFLICT (complaince_id) DO UPDATE
    SET start_date   = EXCLUDED.start_date,
        expiry_date  = EXCLUDED.expiry_date,
        changes_made = EXCLUDED.changes_made,
        updated_at   = now()
RETURNING
    *;

-- name: GetComplaincePdpoRegistrationByComplainceID :one
SELECT * FROM complaince_pdpo_registration WHERE complaince_id=$1;