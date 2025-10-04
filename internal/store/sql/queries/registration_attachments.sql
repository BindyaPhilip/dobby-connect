-- name: GetAttachmentByRegistrationIdAndKey :one
SELECT *
FROM registration_attachments
WHERE registration_id = $1 AND key = $2;

-- name: GetAttachmentIdByRegistrationIdAndKey :one
SELECT id
FROM registration_attachments
WHERE registration_id = $1 AND key = $2;

-- name: GetAttachmentById :one
SELECT *
FROM registration_attachments
WHERE id = $1;

-- name: GetAttachmentsByRegistrationId :many
SELECT *
FROM registration_attachments
WHERE registration_id = $1;

-- name: CreateAttachment :one
INSERT INTO registration_attachments (registration_id, file_name, key) VALUES ($1, $2, $3) RETURNING id;

-- name: UpdateAttachment :exec
UPDATE registration_attachments
SET key = $2, file_name = $3
WHERE id = $1;

-- name: DeleteAttachmentByRegistrationIdAndKey :exec
DELETE FROM registration_attachments
WHERE registration_id = $1 AND key = $2;


-- name: ExistsAttachmentByRegistrationIdAndKey :one
SELECT EXISTS (
    SELECT 1
    FROM registration_attachments
    WHERE registration_id = $1 AND key = $2
);