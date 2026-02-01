-- name: CreateRegistrationDataCollection :one
INSERT INTO registration_data_collections (registration_id,
                                           data_collection_id,
                                           name,
                                           options,
                                           other_data_category,
                                           created_at,
                                           updated_at)
VALUES ($1,
        $2,
        $3,
        $4,
        $5,
        now(),
        now())
ON CONFLICT (registration_id, data_collection_id) DO UPDATE
    SET name       = EXCLUDED.name,
        options    = EXCLUDED.options,
        other_data_category    = EXCLUDED.other_data_category,
        updated_at = now()
RETURNING *;

-- name: DeleteRegistrationDataCollectionsByIdAndScope :exec
DELETE
FROM registration_data_collections rdc
    USING data_collections dc
WHERE rdc.data_collection_id = dc.id
  AND rdc.registration_id = $1
  AND dc.scope = $2;

-- name: GetRegistrationDataCollectionsByIdAndScope :many
SELECT rdc.*
FROM registration_data_collections rdc
         JOIN data_collections dc ON rdc.data_collection_id = dc.id
WHERE rdc.registration_id = $1
  AND dc.scope = $2
ORDER BY rdc.created_at DESC;

-- name: GetRegistrationDataCollectionsByTrackingNumberAndScope :many
SELECT rdc.*
FROM registration_data_collections rdc
         JOIN data_collections dc ON rdc.data_collection_id = dc.id
         JOIN registrations r ON rdc.registration_id = r.id
         JOIN applications a ON r.application_id = a.id
WHERE a.tracking_number = $1
  AND dc.scope = $2
ORDER BY rdc.created_at DESC;

-- name: GetRegistrationDataCollectionsById :many
SELECT *
FROM registration_data_collections
WHERE registration_id = $1;