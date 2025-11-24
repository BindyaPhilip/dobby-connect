-- name: FindAuthAccountID :many
select id from auth.accounts
where name = $1 and entity = $2 and realm = $3;

