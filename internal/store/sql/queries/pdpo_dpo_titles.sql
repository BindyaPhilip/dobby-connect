-- name: CreatePdpoDpoTitle :one
INSERT INTO pdpo_dpo_titles (
    name,
    description,
    status
) VALUES (
             $1, $2, COALESCE($3, 'ACTIVE')
         )
RETURNING *;

-- name: UpdatePdpoDpoTitle :one
UPDATE pdpo_dpo_titles
SET
    name = $2,
    description = $3,
    status = COALESCE($4, 'ACTIVE'),
    updated_at = NOW()
WHERE id = $1
RETURNING *;

-- name: ListPdpoDpoTitles :many
SELECT * FROM pdpo_dpo_titles
WHERE (
          $1::text IS NULL OR
          CONCAT(
                  name, ' ',
                  COALESCE(description, ''), ' ',
                  status
          ) ILIKE '%' || $1::text || '%'
          )
ORDER BY created_at DESC;

-- name: GetPdpoDpoTitleById :one
SELECT
    id,
    name,
    description,
    status,
    created_at,
    updated_at
FROM pdpo_dpo_titles
WHERE id = $1;

-- name: DeletePdpoDpoTitleById :exec
DELETE FROM pdpo_dpo_titles
WHERE id = $1;

