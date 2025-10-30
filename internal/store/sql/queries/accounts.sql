
-- name: CreateAccount :one
INSERT INTO accounts (
    type,
    user_id,
    application_id,
    name,
    first_name,
    last_name,
    is_ugandan,
    email,
    phone)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
RETURNING
    *;

-- name: GetAccountByUserID :one
SELECT * FROM accounts WHERE user_id = $1;