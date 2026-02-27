-- name: GetAttachmentByApplicationIdAndKey :one
SELECT *
FROM application_attachments
WHERE application_id = $1 AND key = $2;

-- name: GetAttachmentIdByApplicationIdAndKey :one
SELECT id
FROM application_attachments
WHERE application_id = $1 AND key = $2;

-- name: GetAttachmentById :one
SELECT *
FROM application_attachments
WHERE id = $1;

-- name: GetAttachmentsByApplicationId :many
SELECT *
FROM application_attachments
WHERE application_id = $1;

-- name: GetAttachmentsByTrackingNumber :many
SELECT *
FROM application_attachments aa JOIN applications a on aa.application_id = a.id
WHERE a.tracking_number = $1;

-- name: CreateAttachment :one
INSERT INTO application_attachments (application_id, file_name, key,mime_type, section) VALUES ($1, $2, $3, $4, $5) ON CONFLICT (application_id, key) DO UPDATE SET file_name =EXCLUDED.file_name,mime_type =EXCLUDED.mime_type RETURNING id;

-- name: CreateAttachmentsBatch :batchmany
INSERT INTO application_attachments (application_id, file_name, key,mime_type, section) VALUES ($1, $2, $3, $4, $5) ON CONFLICT (application_id, key) DO UPDATE SET file_name =EXCLUDED.file_name,mime_type =EXCLUDED.mime_type RETURNING id;

-- name: DeleteAttachmentByApplicationIdAndKey :exec
DELETE FROM application_attachments
WHERE application_id = $1 AND key = $2;


-- name: ExistsAttachmentByApplicationIdAndKey :one
SELECT EXISTS (
    SELECT 1
    FROM application_attachments
    WHERE application_id = $1 AND key = $2
);