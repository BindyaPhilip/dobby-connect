-- name: CreateUserSignature :one
INSERT INTO user_signatures (user_id,
                             file_name)
VALUES ($1, $2)
ON CONFLICT (user_id) DO UPDATE
    SET file_name  = excluded.file_name,
        updated_at = CURRENT_TIMESTAMP
RETURNING *;


-- name: FindUserSignatureByUserId :one
SELECT id,
       user_id,
       file_name,
       created_at,
       updated_at
FROM user_signatures
WHERE user_id = $1;