-- name: DeleteRegistrationSecurityMeasuresByRegistrationID :exec
DELETE FROM registration_security_measures
WHERE registration_id = $1;

-- name: GetRegistrationSecurityMeasuresByRegistrationID :many
SELECT
    id,
    registration_id,
    data_collection_id,
    name,
    options,
    created_at,
    updated_at
FROM registration_security_measures
WHERE registration_id = $1
ORDER BY created_at DESC;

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