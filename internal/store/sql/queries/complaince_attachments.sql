-- name: GetComplainceAttachmentByComplainceIdAndKey :one
SELECT *
FROM complaince_attachments
WHERE complaince_id = $1
  AND key = $2;

-- name: GetComplainceAttachmentIdByComplainceIdAndKey :one
SELECT id
FROM complaince_attachments
WHERE complaince_id = $1
  AND key = $2;

-- name: GetComplainceAttachmentById :one
SELECT *
FROM complaince_attachments
WHERE id = $1;

-- name: GetComplainceAttachmentsByComplainceId :many
SELECT *
FROM complaince_attachments
WHERE complaince_id = $1;

-- name: CreateComplainceAttachment :one
INSERT INTO complaince_attachments (complaince_id, file_name,section, key)
VALUES ($1, $2, $3, $4)
ON CONFLICT (complaince_id, key) DO UPDATE SET filename =EXCLUDED.filename
RETURNING id;

-- name: UpdateComplainceAttachment :exec
UPDATE complaince_attachments
SET key       = $2,
    file_name = $3,
    section = $4
WHERE id = $1;

-- name: DeleteComplainceAttachmentByComplainceIdAndKey :exec
DELETE
FROM complaince_attachments
WHERE complaince_id = $1
  AND key = $2;


-- name: ExistsComplainceAttachmentByComplainceIdAndKey :one
SELECT EXISTS (SELECT 1
               FROM complaince_attachments
               WHERE complaince_id = $1
                 AND key = $2);