-- name: UpsertRegistrationDataCollectionPurpose :one
INSERT INTO registration_data_collection_purposes (
    registration_id,
    purpose,
    retention_period,
    other_law_description 
) VALUES (
             $1, $2, $3, $4
         )
ON CONFLICT (registration_id) DO UPDATE
    SET
        purpose = EXCLUDED.purpose,
        retention_period = EXCLUDED.retention_period,
        other_law_description = EXCLUDED.other_law_description
RETURNING *;

-- name: GetRegistrationDataCollectionPurposeByRegistrationId :one
SELECT * FROM registration_data_collection_purposes rdcp
WHERE registration_id = $1;

-- name: DeleteRegistrationDataCollectionLawByRegistrationId :exec
DELETE FROM registration_data_collection_laws
WHERE registration_id = $1;

-- name: CreateRegistrationDataCollectionLaw :one
INSERT INTO registration_data_collection_laws(registration_id, law_id) VALUES ($1, $2) RETURNING *;

-- name: ListRegistrationDataCollectionLawsByRegistrationId :many
SELECT rl.*,l.name as law_name  FROM registration_data_collection_laws rl
              JOIN laws_for_data_collection l ON rl.law_id = l.id
WHERE rl.registration_id = $1;

