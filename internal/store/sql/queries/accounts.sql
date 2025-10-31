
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
SELECT a.*, ap.tracking_number FROM accounts a JOIN applications ap ON ap.id = a.application_id WHERE a.user_id = $1;


-- name: GetAccountByApplicationID :one
SELECT * FROM accounts WHERE application_id = $1;