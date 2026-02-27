-- name: UpsertAudit :one
INSERT INTO audits (application_id,
                    registry_id,
                    date_time, purpose, officer_id,
                    title, scope_summary,
                    intended_audience, created_at,
                    updated_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8,
        now(), now())
ON CONFLICT (application_id)
    DO UPDATE SET date_time        = excluded.date_time,
                  purpose          = excluded.purpose,
                  officer_id=excluded.officer_id,
                  title=excluded.title,
                  scope_summary=excluded.scope_summary,
                  intended_audience=excluded.intended_audience,
                  updated_at       = now()
RETURNING *;

-- name: GetAuditByTrackingNumber :one
SELECT au.id,
       a.tracking_number,
       a.status as application_status,
       au.application_id,
       au.registry_id,
       au.date_time,
       au.purpose,
       au.officer_id,
       au.title,
       au.scope_summary,
       au.intended_audience,
       r.name,
       r.email,
       r.street_address,
       r.phone,
       r.village_id,
       au.created_at,
       au.updated_at
FROM audits au
         JOIN applications a ON au.application_id = a.id
         JOIN registry r ON au.registry_id = r.id
WHERE a.tracking_number = $1;

-- name: UpsertAuditExecutiveSummary :one
INSERT INTO audit_executive_summary (audit_id,
                                     summary_text,
                                     key_compliance_findings,
                                     overall_compliance_status,
                                     next_audit_date,
                                     created_at,
                                     updated_at)
VALUES ($1, $2, $3, $4, $5,
        now(), now())
ON CONFLICT (audit_id)
    DO UPDATE SET summary_text             = excluded.summary_text,
                  key_compliance_findings  = excluded.key_compliance_findings,
                  overall_compliance_status=excluded.overall_compliance_status,
                  next_audit_date=excluded.next_audit_date,
                  updated_at               = now()
RETURNING *;

-- name: UpsertAuditOverview :one
INSERT INTO audit_overview (audit_id, background, organization_description,
                            entry_meeting_date, data_collection_methods,
                            created_at,
                            updated_at)
VALUES ($1, $2, $3, $4, $5,
        now(), now())
ON CONFLICT (audit_id)
    DO UPDATE SET background               = excluded.background,
                  organization_description = excluded.organization_description,
                  entry_meeting_date=excluded.entry_meeting_date,
                  data_collection_methods=excluded.data_collection_methods,
                  updated_at               = now()
RETURNING *;

-- name: UpsertAuditReviewAndScope :one
INSERT INTO audit_review_and_scope (audit_id, departments_audited,
                                    audit_location,
                                    expected_action_from_findings,
                                    documentation_summary,
                                    interviews_summary,
                                    sampling_summary,
                                    rating_methodology_summary,
                                    thematic_areas_audited,
                                    created_at,
                                    updated_at)
VALUES ($1, $2, $3, $4, $5,
        $6, $7, $8,
        $9, now(), now())
ON CONFLICT (audit_id)
    DO UPDATE SET departments_audited           = excluded.departments_audited,
                  audit_location                = excluded.audit_location,
                  expected_action_from_findings = excluded.expected_action_from_findings,
                  documentation_summary         = excluded.documentation_summary,
                  interviews_summary            = excluded.interviews_summary,
                  sampling_summary              = excluded.sampling_summary,
                  rating_methodology_summary    = excluded.rating_methodology_summary,
                  thematic_areas_audited        = excluded.thematic_areas_audited,
                  updated_at                    = now()
RETURNING *;

-- name: UpsertAuditOverallRating :one
INSERT INTO audit_overall_rating (audit_id, overall_assurance_rating, comments,
                                  created_at, updated_at)
VALUES ($1, $2, $3, now(), now())
ON CONFLICT (audit_id)
    DO UPDATE SET overall_assurance_rating = excluded.overall_assurance_rating,
                  comments                 = excluded.comments,
                  updated_at               = now()
RETURNING *;

-- name: UpsertAuditRecommendation :one
INSERT INTO audit_recommendations (audit_id, recommendations, additional_recommendations,
                                   created_at, updated_at)
VALUES ($1, $2, $3, now(), now())
ON CONFLICT (audit_id)
    DO UPDATE SET recommendations            = excluded.recommendations,
                  additional_recommendations = excluded.additional_recommendations,
                  updated_at                 = now()
RETURNING *;

-- name: DeleteAuditFindingsByAuditIdAndScope :exec
DELETE
FROM audit_findings af
    USING audit_sections aus
WHERE af.section_id = aus.id
  AND af.audit_id = $1
  AND aus.scope = $2;

-- name: GetAuditFindingsByScopeAndTrackingNumber :many
SELECT af.id, af.section_id, af.assurance_rating, aus.description
FROM audit_findings af
         JOIN audit_sections aus ON af.section_id = aus.id
         JOIN audits au ON af.audit_id = au.id
         JOIN applications a ON au.application_id = a.id
WHERE aus.scope = $2
  AND a.tracking_number = $1;

-- name: GetAuditReviewAndScopeByTrackingNumber :one
SELECT ars.*
FROM audit_review_and_scope ars
         JOIN audits au ON ars.audit_id = au.id
         JOIN applications a ON au.application_id = a.id
WHERE a.tracking_number = $1;

-- name: GetAuditOverviewByTrackingNumber :one
SELECT ao.*
FROM audit_overview ao
         JOIN audits au ON ao.audit_id = au.id
         JOIN applications a ON au.application_id = a.id
WHERE a.tracking_number = $1;

-- name: GetAuditExecutiveSummaryByTrackingNumber :one
SELECT ao.*
FROM audit_executive_summary ao
         JOIN audits au ON ao.audit_id = au.id
         JOIN applications a ON au.application_id = a.id
WHERE a.tracking_number = $1;

-- name: GetAuditOverallRatingByTrackingNumber :one
SELECT ao.*
FROM audit_overall_rating ao
         JOIN audits au ON ao.audit_id = au.id
         JOIN applications a ON au.application_id = a.id
WHERE a.tracking_number = $1;

-- name: GetAuditRecommendationsByTrackingNumber :one
SELECT ao.*
FROM audit_recommendations ao
         JOIN audits au ON ao.audit_id = au.id
         JOIN applications a ON au.application_id = a.id
WHERE a.tracking_number = $1;

-- name: CreateAuditFinding :one
INSERT INTO audit_findings(audit_id, section_id,
                           assurance_rating)
VALUES ($1, $2, $3)
RETURNING *;

-- name: CreateAuditFindingRequirement :one
INSERT INTO audit_finding_requirements(audit_finding_id, requirement_id, findings)
VALUES ($1, $2, $3)
RETURNING *;

-- name: GetAuditFindingRequirementsById :many
SELECT afr.requirement_id, ar.description, afr.findings
FROM audit_finding_requirements afr
         JOIN audit_requirements ar ON afr.requirement_id = ar.id
WHERE afr.audit_finding_id = $1;
-- name: GetAuditSectionById :one
SELECT *
FROM audit_sections
WHERE id = $1;

-- name: ListAuditSections :many
SELECT *
FROM audit_sections
WHERE (NOT COALESCE(@has_search::boolean, false)
    OR CONCAT_WS(
               ' ',
               description) ILIKE '%' || @search::text || '%'
    )
  AND (NOT COALESCE(@has_scope::boolean, false)
    OR (
           scope = @scope
           ))
ORDER BY scope, position;

-- name: GetAuditSectionsByScope :many
SELECT *
FROM audit_sections
WHERE scope = $1;

-- name: GetAuditRequirements :many
SELECT *
FROM audit_requirements
WHERE section_id = $1;

-- name: ListAudits :many
SELECT au.id,
       au.application_id,
       au.registry_id,
       au.date_time,
       au.purpose,
       au.officer_id,
       au.title,
       au.scope_summary,
       au.intended_audience,
       au.report_filename,
       r.name,
       r.email,
       r.street_address,
       r.phone,
       r.village_id,
       get_application_handlers(a.id) AS handlers,
       a.tracking_number,
       a.status                       AS application_status,
       a.created_at                   AS application_created_at,
       a.updated_at                   AS application_updated_at
FROM audits au
         JOIN applications a ON a.id = au.application_id
         JOIN registry r ON au.registry_id = r.id
WHERE (NOT COALESCE(@has_search::boolean, false)
    OR CONCAT_WS(
               ' ',
               a.tracking_number,
               r.name, r.email, r.street_address, r.phone
       ) ILIKE '%' || @search::text || '%'
    )
  AND (a.status !='DRAFT' AND
    (NOT COALESCE(@has_status::boolean, false)
        OR (
         a.status = @status
         ))
    )
  AND (
    (NOT COALESCE(@has_user_id::boolean, false)
        OR (
         a.user_id = @user_id
         ))
    )
  AND (@start_date::timestamp = '0001-01-01 00:00:00' OR au.created_at >= @start_date::timestamp)
  AND (@end_date::timestamp = '0001-01-01 00:00:00' OR au.created_at <= @end_date::timestamp)
ORDER BY a.created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountAudits :one
SELECT COUNT(*) AS total
FROM audits au
         JOIN applications a ON a.id = au.application_id
         JOIN registry r ON au.registry_id = r.id
WHERE (NOT COALESCE(@has_search::boolean, false)
    OR CONCAT_WS(
               ' ',
               a.tracking_number,
               r.name, r.email, r.street_address, r.phone
       ) ILIKE '%' || @search::text || '%'
    )
  AND (a.status !='DRAFT' AND
    (NOT COALESCE(@has_status::boolean, false)
        OR (
         a.status = @status
         ))
    )
  AND (
    (NOT COALESCE(@has_user_id::boolean, false)
        OR (
         a.user_id = @user_id
         ))
    )
  AND (@start_date::timestamp = '0001-01-01 00:00:00' OR au.created_at >= @start_date::timestamp)
  AND (@end_date::timestamp = '0001-01-01 00:00:00' OR au.created_at <= @end_date::timestamp);
