-- name: UpsertDpiaProcessingContext :one
INSERT INTO dpia_data_processing_context (dpia_id,
                                          individual_relationship,
                                          other_individual_relationship,
                                          individual_data_control,
                                          individuals_expect_data_usage,
                                          includes_children_or_vulnerable_data,
                                          individuals_are_paid,
                                          data_accuracy_measures,
                                          prior_risk_and_innovation_assessment,
                                          is_novel_processing,
                                          state_of_technology,
                                          has_public_concern,
                                          adheres_to_approved_code_of_conduct,
                                          created_at,
                                          updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, now(), now())
ON CONFLICT (dpia_id) DO UPDATE
    SET individual_relationship              = excluded.individual_relationship,
        other_individual_relationship        = excluded.other_individual_relationship,
        individual_data_control              = excluded.individual_data_control,
        individuals_expect_data_usage        = excluded.individuals_expect_data_usage,
        includes_children_or_vulnerable_data = excluded.includes_children_or_vulnerable_data,
        individuals_are_paid                 = excluded.individuals_are_paid,
        data_accuracy_measures= excluded.data_accuracy_measures,
        prior_risk_and_innovation_assessment= excluded.prior_risk_and_innovation_assessment,
        is_novel_processing= excluded.is_novel_processing,
        state_of_technology= excluded.state_of_technology,
        has_public_concern= excluded.has_public_concern,
        adheres_to_approved_code_of_conduct= excluded.adheres_to_approved_code_of_conduct,
        updated_at                           = now()
RETURNING *;

-- name: GetDpiaProcessingContextByTrackingNumber :one
SELECT dpc.*
FROM dpia_data_processing_context dpc
         JOIN data_protection_impact_assessment dpia ON dpc.dpia_id = dpia.id
         JOIN applications a ON dpia.application_id = a.id
WHERE a.tracking_number = $1;