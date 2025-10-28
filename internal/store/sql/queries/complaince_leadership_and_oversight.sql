-- name: UpsertComplainceLeadershipAndOversight :one
INSERT INTO complaince_leadership_and_oversight (complaince_id, reporting_line, has_senior_management_access,has_performance_appraisal,performance_appraisal_filename,has_job_description,
                                                 job_description_filename,senior_management_meeting_frequency, allocated_resources)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
ON CONFLICT (complaince_id) DO UPDATE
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

-- name: GetComplainceLeadershipAndOversightByComplainceID :one
SELECT *
FROM complaince_leadership_and_oversight
WHERE complaince_id = $1;

-- name: DeleteComplainceLeadershipTeamMembers :exec
DELETE
FROM complaince_leadership_and_oversight_team_members
WHERE complaince_lao_id = $1;

-- name: AddComplainceLeadershipTeamMember :one
INSERT INTO complaince_leadership_and_oversight_team_members
    (complaince_lao_id, name, position)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetComplainceLeadershipTeamMembersByLeadershipID :many
SELECT * FROM complaince_leadership_and_oversight_team_members WHERE complaince_lao_id = $1;