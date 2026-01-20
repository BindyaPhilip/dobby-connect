-- name: CreateUserSignature :one
WITH deactivated AS (
    UPDATE user_signatures
        SET status = 'INACTIVE'
        WHERE user_id = $1 AND status = 'ACTIVE'
)
INSERT INTO user_signatures (
    user_id,
    file_name,
    status
)
VALUES (
           $1, $2, COALESCE($3, 'ACTIVE')
       )
ON CONFLICT (file_name) DO UPDATE
    SET
        status = EXCLUDED.status,
        updated_at = CURRENT_TIMESTAMP
RETURNING *;


-- name: FindActiveSignaturesByUserId :one
SELECT
    id,
    user_id,
    file_name,
    status,
    created_at,
    updated_at
FROM user_signatures
WHERE user_id = $1
  AND status = 'ACTIVE' limit 1;