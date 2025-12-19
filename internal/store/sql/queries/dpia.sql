-- name: UpsertDpia :one
INSERT INTO data_protection_impact_assessment (application_id,
                                               registry_id,
                                               processing_activity_description,
                                               processing_activity_purpose,
                                               processing_activity_legal_basis,
                                               data_collected_secondary_purpose,
                                               secondary_processing_legal_basis,
                                               function_creep_prevention,
                                               individual_processing_benefits,
                                               company_processing_benefits, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, now(), now())
ON CONFLICT (application_id) DO UPDATE
    SET processing_activity_description  = EXCLUDED.processing_activity_description,
        processing_activity_purpose      = EXCLUDED.processing_activity_purpose,
        processing_activity_legal_basis  = EXCLUDED.processing_activity_legal_basis,
        data_collected_secondary_purpose = EXCLUDED.data_collected_secondary_purpose,
        secondary_processing_legal_basis = EXCLUDED.secondary_processing_legal_basis,
        function_creep_prevention        = EXCLUDED.function_creep_prevention,
        individual_processing_benefits   = EXCLUDED.individual_processing_benefits,
        company_processing_benefits      = EXCLUDED.company_processing_benefits,
        updated_at                       = now()
RETURNING *;

-- name: GetDpiaByTrackingNumber :one
SELECT dpia.*,
       a.tracking_number,
       a.status as application_status
FROM data_protection_impact_assessment dpia
         JOIN applications a ON dpia.application_id = a.id
WHERE a.tracking_number = $1;


-- name: GetDpiaByApplicationID :one
SELECT *
FROM data_protection_impact_assessment
WHERE application_id = $1;



