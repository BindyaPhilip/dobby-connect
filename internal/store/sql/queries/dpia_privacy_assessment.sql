-- name: UpsertDpiaPrivacyAssessment :one
INSERT INTO dpia_privacy_assessment (dpia_id,
                                     data_collection_id,
                                     name,
                                     options,
                                     other_description,
                                     dpia_place,
                                     created_at,
                                     updated_at)
VALUES ($1, $2, $3, $4, $5,$6, now(), now())
ON CONFLICT (dpia_id) DO UPDATE
    SET data_collection_id = EXCLUDED.data_collection_id,
        name               = EXCLUDED.name,
        options            = EXCLUDED.options,
        dpia_place         = EXCLUDED.dpia_place,
        other_description         = EXCLUDED.other_description,
        updated_at         = now()
RETURNING *;


-- name: GetDpiaPrivacyAssessmentByTrackingNumber :one
SELECT dpa.*
FROM dpia_privacy_assessment dpa
         JOIN data_protection_impact_assessment dpia ON dpa.dpia_id = dpia.id
         JOIN applications a ON dpia.application_id = a.id
WHERE a.tracking_number = $1;