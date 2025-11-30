-- name: DeleteRegistrationSecurityMeasuresByRegistrationID :exec
DELETE FROM registration_security_measures
WHERE registration_id = $1;

-- name: GetRegistrationSecurityMeasuresByTrackingNumber :many
SELECT
    rsm.*
FROM registration_security_measures rsm
         JOIN registrations r ON rsm.registration_id = r.id
         JOIN applications a ON r.application_id = a.id
WHERE a.tracking_number = $1
ORDER BY rsm.created_at;


-- name: GetRegistrationSecurityMeasuresByRegistrationID :many
SELECT
    *
FROM registration_security_measures
WHERE registration_id = $1
ORDER BY created_at;

-- name: CreateRegistrationSecurityMeasures :one
INSERT INTO registration_security_measures (
    registration_id,
    data_collection_id,
    name,
    options,
    created_at,
    updated_at
) VALUES (
             $1,
             $2,
             $3,
             $4,
             now(),
             now()
         )
ON CONFLICT (registration_id, data_collection_id) DO UPDATE
    SET
        name = EXCLUDED.name,
        options = EXCLUDED.options,
        updated_at = now()
RETURNING
    id,
    registration_id,
    data_collection_id,
    name,
    options,
    created_at,
    updated_at;