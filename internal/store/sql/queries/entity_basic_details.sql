-- name: UpsertEntityBasicDetail :one
INSERT INTO entity_basic_details (
    registration_number,
    entity_type,
    organisation_name,
    registration_id
) VALUES (
             $1, $2, $3, $4
         )
ON CONFLICT (registration_id) DO UPDATE
    SET
        registration_number = EXCLUDED.registration_number,
        entity_type = EXCLUDED.entity_type,
        organisation_name = EXCLUDED.organisation_name
RETURNING *;

-- name: FindEntityBasicDetailByRegistrationNumber :one
SELECT
    id,
    registration_number,
    entity_type,
    organisation_name,
    registration_id
FROM entity_basic_details
WHERE registration_number = $1;

-- name: FindEntityBasicDetailByRegistrationId :one
SELECT
    id,
    registration_number,
    entity_type,
    organisation_name,
    registration_id
FROM entity_basic_details
WHERE registration_id = $1;

-- name: UpdateEntityBasicDetails :one
UPDATE entity_basic_details
SET
    registration_number = $2,
    entity_type = $3,
    organisation_name = $4
WHERE id = $1
RETURNING
    id,
    registration_number,
    entity_type,
    organisation_name,
    registration_id;

-- name: ExistsEntityBasicDetailByRegistrationNumber :one
SELECT EXISTS(SELECT 1 FROM entity_basic_details WHERE registration_number = $1 AND registration_id != $2);