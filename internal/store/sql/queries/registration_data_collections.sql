-- name: CreateRegistrationDataCollection :one
INSERT INTO registration_data_collections (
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

-- name: DeleteRegistrationDataCollectionsByRegistrationID :exec
DELETE FROM registration_data_collections
WHERE registration_id = $1;

-- name: GetRegistrationDataCollectionsByRegistrationID :many
SELECT
    id,
    registration_id,
    data_collection_id,
    name,
    options,
    created_at,
    updated_at
FROM registration_data_collections
WHERE registration_id = $1
ORDER BY created_at DESC;

-- name: DeleteRegistrationChildrenDataByRegistrationID :exec
DELETE FROM registration_children_data
WHERE registration_id = $1;

-- name: GetRegistrationChildrenDataByTrackingNumber :many
SELECT
    rcd.*
FROM registration_children_data rcd
         JOIN registrations r ON rcd.registration_id = r.id
         JOIN applications a ON r.application_id = a.id
WHERE a.tracking_number = $1
ORDER BY rcd.created_at;


-- name: GetRegistrationChildrenDataByRegistrationID :many
SELECT
    *
FROM registration_children_data
WHERE registration_id = $1
ORDER BY created_at;

-- name: CreateRegistrationChildrenData :one
INSERT INTO registration_children_data (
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