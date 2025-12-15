-- name: GetApplicationKpi :one
-- name: GetApplicationKpi :many
SELECT
    CASE
        WHEN a.type = 'REGISTRATION' THEN 'registrations'
        WHEN a.type = 'RENEWAL' THEN 'renewals'
        WHEN a.type = 'CHANGE_OF_PARTICULARS' THEN 'change_particulars'
        WHEN a.type = 'DEREGISTRATION' THEN 'deregistrations'
        WHEN a.type = 'COMPLIANCE' THEN 'compliance'
        WHEN a.type = 'REMEDIAL_ACTION_PLAN' THEN 'rap'
        WHEN a.type = 'COMPLAINT' THEN 'complaints'
        WHEN a.type = 'BREACH' THEN 'breaches'
        WHEN a.type = 'DOCUMENT_CERTIFICATION' THEN 'document_certification'
        WHEN a.type = 'DATA_PROTECTION_AND_IMPACT_ASSESSMENT' THEN 'dpia'
        WHEN a.type = 'ADEQUACY_ASSESSMENT' THEN 'adequacy'
        WHEN a.type = 'AUDITS' THEN 'audits'
        WHEN a.type = 'INSPECTIONS' THEN 'inspections'
        ELSE 'other'
        END AS kpi_key,
    COUNT(*) AS total
FROM applications a
GROUP BY kpi_key;