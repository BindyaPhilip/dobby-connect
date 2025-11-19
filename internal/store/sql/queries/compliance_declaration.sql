-- name: UpsertComplianceDeclaration :one
INSERT INTO compliance_declaration (compliance_id,
                                      declarant_name,
                                      person_submitting_name,
                                      person_submitting_title,
                                      date_submitted,
                                      created_at,
                                      updated_at)
VALUES ($1,
        $2,
        $3,
        $4,
        $5,
        now(),
        now())
ON CONFLICT (compliance_id) DO UPDATE
SET declarant_name = $2,
    person_submitting_name=$3,
    person_submitting_title =$4,
    date_submitted = $5,
    updated_at=now()
RETURNING *;


-- name: FindComplianceDeclarationByComplianceID :one
SELECT * FROM compliance_declaration WHERE compliance_id = $1;