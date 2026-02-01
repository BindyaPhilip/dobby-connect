-- Compliance Audits
-- name: UpsertComplianceAudit :one
INSERT INTO compliance_audits (
    compliance_id, conducted_audits, key_findings_summary, implemented_measures
) VALUES (
             $1, $2, $3, $4
         )
ON CONFLICT (compliance_id)
    DO UPDATE SET
                  conducted_audits = EXCLUDED.conducted_audits,
                  key_findings_summary = EXCLUDED.key_findings_summary,
                  implemented_measures = EXCLUDED.implemented_measures
RETURNING *;

-- name: GetComplianceAuditByComplianceID :one
SELECT * FROM compliance_audits
WHERE compliance_id = $1;

-- name: GetComplianceAuditByID :one
SELECT * FROM compliance_audits
WHERE id = $1;

-- name: DeleteComplianceAudit :exec
DELETE FROM compliance_audits
WHERE id = $1;


-- Audit Categories
-- name: AddAuditCategory :one
INSERT INTO compliance_audit_categories (
    audits_id, category_type, category_name, number_of_audits, implementation_percentage, audit_document_path
) VALUES (
             $1, $2, $3, $4, $5, $6
         ) returning *;

-- name: GetAuditCategoriesByAuditID :many
SELECT * FROM compliance_audit_categories
WHERE audits_id = $1;

-- name: GetAuditCategoriesByType :many
SELECT * FROM compliance_audit_categories
WHERE audits_id = $1 AND category_type = $2;

-- name: DeleteAuditCategory :exec
DELETE FROM compliance_audit_categories
WHERE audits_id = $1 AND category_type = $2 AND category_name = $3;

-- name: DeleteAllAuditCategories :exec
DELETE FROM compliance_audit_categories
WHERE audits_id = $1;

-- Combined queries for complete audit data


