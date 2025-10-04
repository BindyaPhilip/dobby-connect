-- name: CreatePdpoDpoTitle :one
INSERT INTO pdpo_dpo_titles (
    name,
    description,
    status
) VALUES (
             $1, $2, $3
         )
RETURNING
    id,
    name,
    description,
    status,
    created_at,
    updated_at;

-- name: UpdatePdpoDpoTitle :one
UPDATE pdpo_dpo_titles
SET
    name = $2,
    description = $3,
    status = $4,
    updated_at = NOW()
WHERE id = $1
RETURNING
    id,
    name,
    description,
    status,
    created_at,
    updated_at;

-- name: ListPdpoDpoTitles :many
SELECT
    id,
    name,
    description,
    status,
    created_at,
    updated_at
FROM pdpo_dpo_titles
WHERE (
          $1::text IS NULL OR
          CONCAT(
                  name, ' ',
                  COALESCE(description, ''), ' ',
                  status
          ) ILIKE '%' || $1::text || '%'
          )
ORDER BY created_at DESC;
