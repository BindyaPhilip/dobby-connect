-- name: UpsertDpiaProcessingScope :one
INSERT INTO dpia_processing_scope (dpia_id,
                                   data_processing_justification,
                                   data_collection_frequency,
                                   data_collection_procedures,
                                   retention_policy,
                                   retention_justification,
                                   geographical_scope_and_regulatory_impact,
                                   storage_methods_and_security,
                                   processing_intrusiveness_assessment,
                                   created_at,
                                   updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, now(), now())
ON CONFLICT (dpia_id) DO UPDATE
    SET data_processing_justification           = excluded.data_processing_justification,
        data_collection_frequency               = excluded.data_collection_frequency,
        data_collection_procedures               = excluded.data_collection_procedures,
        retention_policy=excluded.retention_policy,
        retention_justification=excluded.retention_justification,
        geographical_scope_and_regulatory_impact=excluded.geographical_scope_and_regulatory_impact,
        storage_methods_and_security=excluded.storage_methods_and_security,
        processing_intrusiveness_assessment=excluded.processing_intrusiveness_assessment,
        updated_at                              = now()
RETURNING *;


-- name: CreateDpiaProcessingScopePersonData :one
INSERT INTO dpia_processing_scope_person_data (
    dpia_id,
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
ON CONFLICT (dpia_id, data_collection_id) DO UPDATE
    SET
        name = EXCLUDED.name,
        options = EXCLUDED.options,
        updated_at = now()
RETURNING
    id,
    dpia_id,
    data_collection_id,
    name,
    options,
    created_at,
    updated_at;

-- name: DeleteDpiaProcessingScopePersonDataByDpiaID :exec
DELETE FROM dpia_processing_scope_person_data
WHERE dpia_id = $1;

-- name: GetDpiaProcessingScopePersonDataByDpiaID :many
SELECT
    id,
    dpia_id,
    data_collection_id,
    name,
    options,
    created_at,
    updated_at
FROM dpia_processing_scope_person_data
WHERE dpia_id = $1
ORDER BY created_at DESC;

-- name: GetDpiaProcessingScopeByTrackingNumber :one
SELECT dps.*
FROM dpia_processing_scope dps
         JOIN data_protection_impact_assessment dpia ON dps.dpia_id = dpia.id
         JOIN applications a ON dpia.application_id = a.id
WHERE a.tracking_number = $1;
