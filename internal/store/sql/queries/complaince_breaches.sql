-- Data Security Breaches
-- name: UpsertComplianceBreach :one
INSERT INTO complaince_breaches (
    complaince_id, suffered_breaches, frequent_cause_description, preventive_measures_implemented
) VALUES (
             $1, $2, $3, $4
         )
ON CONFLICT (complaince_id)
    DO UPDATE SET
                  suffered_breaches = EXCLUDED.suffered_breaches,
                  frequent_cause_description = EXCLUDED.frequent_cause_description,
                  preventive_measures_implemented = EXCLUDED.preventive_measures_implemented
RETURNING *;

-- name: GetComplianceBreachByComplianceID :one
SELECT * FROM complaince_breaches
WHERE complaince_id = $1;

-- name: GetComplianceBreachByID :one
SELECT * FROM complaince_breaches
WHERE id = $1;

-- name: DeleteComplianceBreach :exec
DELETE FROM complaince_breaches
WHERE id = $1;

-- name: DeleteComplianceBreachByComplianceID :exec
DELETE FROM complaince_breaches
WHERE complaince_id = $1;

-- Breach Details
-- name: AddBreachDetail :one
INSERT INTO complaince_breach_details (
    breaches_id, breach_type_id, breach_type_other, number_of_breaches, breach_year, resolved_count, pending_count
) VALUES (
             $1, $2, $3, $4, $5, $6, $7
         )
RETURNING *;

-- name: GetBreachDetailsByBreachID :many
SELECT cbd.*, bt.name as breach_type_name FROM complaince_breach_details cbd
         JOIN breach_types bt ON cbd.breach_type_id = bt.id
WHERE cbd.breaches_id = $1;

-- name: DeleteAllBreachDetails :exec
DELETE FROM complaince_breach_details
WHERE breaches_id = $1;
