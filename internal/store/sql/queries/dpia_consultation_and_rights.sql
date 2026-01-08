-- name: UpsertDpiaConsultationAndRights :one
INSERT INTO dpia_consultation_and_rights (dpia_id,
                                          individual_data_control,
                                          has_sufficient_information_for_transparency,
                                          stakeholder_consultation,
                                          unplanned_consultation_justification,
                                          organization_involvement,
                                          notification_mechanism,
                                          requires_processor_assistance,
                                          requires_expert_assistance,
                                          data_subject_rights,
                                          relies_on_consent,
                                          consent_mechanism,
                                          international_safeguard_mechanisms,
                                          created_at,
                                          updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9,
        $10, $11, $12, $13,
        now(), now())
ON CONFLICT (dpia_id) DO UPDATE
    SET individual_data_control                     = excluded.individual_data_control,
        has_sufficient_information_for_transparency = excluded.has_sufficient_information_for_transparency,
        stakeholder_consultation                    = excluded.stakeholder_consultation,
        unplanned_consultation_justification        = excluded.unplanned_consultation_justification,
        organization_involvement                    = excluded.organization_involvement,
        notification_mechanism                      = excluded.notification_mechanism,
        requires_processor_assistance               = excluded.requires_processor_assistance,
        requires_expert_assistance                  = excluded.requires_expert_assistance,
        data_subject_rights                         = excluded.data_subject_rights,
        relies_on_consent                           = excluded.relies_on_consent,
        consent_mechanism                           = excluded.consent_mechanism,
        international_safeguard_mechanisms          = excluded.international_safeguard_mechanisms,
        updated_at                                  = now()
RETURNING *;


-- name: GetDpiaConsultationAndRightsByTrackingNumber :one
SELECT dcar.*
FROM dpia_consultation_and_rights dcar
         JOIN data_protection_impact_assessment dpia ON dcar.dpia_id = dpia.id
         JOIN applications a ON dpia.application_id = a.id
WHERE a.tracking_number = $1;

-- name: DeleteDpiaRiskAssessmentConsultationByDpiaID :exec
DELETE
FROM dpia_consultation_and_rights
WHERE dpia_id = $1;
