-- name: CreateChangeMade :one
INSERT INTO changes_made (registry_id,
                          application_id,
                          changes, created_at, updated_at)
VALUES ($1, $2, $3, now(), now())
RETURNING
    *;

-- name: GetChangesMadeByRegistryID :many
SELECT * FROM changes_made WHERE registry_id = $1;