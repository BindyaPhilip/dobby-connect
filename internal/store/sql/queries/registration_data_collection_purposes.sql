-- name: CreateRegistrationDataCollectionPurpose :one
INSERT INTO registration_data_collection_purposes (
    registration_id,
    purpose,
    law_for_data_collection_id,
    total_records,
    percentage_annual_growth,
    retention_period
) VALUES (
             $1, $2, $3, $4, $5, $6
         )
ON CONFLICT (registration_id) DO UPDATE
    SET
        purpose = EXCLUDED.purpose,
        law_for_data_collection_id = EXCLUDED.law_for_data_collection_id,
        total_records = EXCLUDED.total_records,
        percentage_annual_growth = EXCLUDED.percentage_annual_growth,
        retention_period = EXCLUDED.retention_period
RETURNING *;

-- name: GetRegistrationDataCollectionPurposeByRegistrationId :one
SELECT *,l.name as law_name
FROM registration_data_collection_purposes rdcp
JOIN laws_for_data_collection l ON rdcp.law_for_data_collection_id = l.id
WHERE registration_id = $1;

-- name: DeleteRegistrationDataCollectionPurposeByRegistrationId :exec
DELETE FROM registration_data_collection_purposes
WHERE registration_id = $1;