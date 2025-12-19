-- name: UpsertDpiaProcessingNature :one
INSERT INTO dpia_data_processing_nature (dpia_id,
                                         data_deletion_protocol,
                                         data_sources,
                                         data_sources_other_description,
                                         data_recipients,
                                         data_third_party_recipients,
                                         data_automated_decisions_processing,
                                         created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, now(), now())
ON CONFLICT (dpia_id) DO UPDATE
    SET data_deletion_protocol              = excluded.data_deletion_protocol,
        data_sources                        = excluded.data_sources,
        data_sources_other_description      = excluded.data_sources_other_description,
        data_recipients                     = excluded.data_recipients,
        data_third_party_recipients         = excluded.data_third_party_recipients,
        data_automated_decisions_processing = excluded.data_automated_decisions_processing,
        updated_at                          = now()
RETURNING *;


-- name: GetDpiaProcessingNatureByTrackingNumber :one
SELECT dps.*
FROM dpia_data_processing_nature dps
         JOIN data_protection_impact_assessment dpia ON dps.dpia_id = dpia.id
         JOIN applications a ON dpia.application_id = a.id
WHERE a.tracking_number = $1;
