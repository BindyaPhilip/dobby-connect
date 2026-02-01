-- name: UpsertComplianceLeadershipAndOversight :one
INSERT INTO compliance_leadership_and_oversight (compliance_id, reporting_line, has_senior_management_access,has_performance_appraisal,performance_appraisal_filename,has_job_description,
                                                 job_description_filename,senior_management_meeting_frequency, allocated_resources)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
ON CONFLICT (compliance_id) DO UPDATE
    SET reporting_line                      = EXCLUDED.reporting_line,
        has_senior_management_access        = EXCLUDED.has_senior_management_access,
        has_performance_appraisal        = EXCLUDED.has_performance_appraisal,
        performance_appraisal_filename = EXCLUDED.performance_appraisal_filename,
        has_job_description        = EXCLUDED.has_job_description,
        job_description_filename =EXCLUDED.job_description_filename,
        senior_management_meeting_frequency = EXCLUDED.senior_management_meeting_frequency,
        allocated_resources                 = EXCLUDED.allocated_resources
RETURNING
    *;

-- name: GetComplianceLeadershipAndOversightByComplianceID :one
SELECT *
FROM compliance_leadership_and_oversight
WHERE compliance_id = $1;

-- name: DeleteComplianceLeadershipTeamMembers :exec
DELETE
FROM compliance_leadership_and_oversight_team_members
WHERE compliance_lao_id = $1;

-- name: AddComplianceLeadershipTeamMember :one
INSERT INTO compliance_leadership_and_oversight_team_members
    (compliance_lao_id, name, position)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetComplianceLeadershipTeamMembersByLeadershipID :many
SELECT * FROM compliance_leadership_and_oversight_team_members WHERE compliance_lao_id = $1;