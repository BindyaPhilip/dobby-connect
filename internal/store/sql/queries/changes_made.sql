-- name: CreateChangesMadeBatch :batchmany
INSERT INTO changes_made (registry_id,
                          application_id,
                          section,
                          field_name,
                          changes, created_at, updated_at)
VALUES ($1, $2, $3, $4, $5, now(), now())
ON CONFLICT (application_id, section, field_name) DO UPDATE SET changes = excluded.changes
RETURNING
    *;

-- name: GetChangesMadeByRegistryIDAndApplicationId :many
SELECT *
FROM changes_made
WHERE registry_id = $1 AND application_id = $2
ORDER BY created_at DESC
LIMIT 1;


-- name: GetChangesMadeByTrackingNumber :many
SELECT *
FROM changes_made cm
         JOIN applications a ON cm.application_id = a.id
WHERE a.tracking_number = $1
ORDER BY cm.created_at;

-- name: CheckNameChangedByTrackingNumber :one
SELECT EXISTS(SELECT 1
              FROM changes_made cm
                       JOIN applications a ON cm.application_id = a.id
              WHERE cm.section = 'INTRODUCTION'
                AND cm.field_name IN ('OrganizationName', 'FirstName', 'LastName')
                AND a.tracking_number = $1);