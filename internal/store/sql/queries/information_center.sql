-- queries/information_center.sql

-- name: CreateInformationCenterCategory :one
INSERT INTO information_center_categories (icon, name)
VALUES ($1, $2)
RETURNING *;

-- name: GetInformationCenterCategory :one
SELECT * FROM information_center_categories
WHERE id = $1 LIMIT 1;

-- name: ListInformationCenterCategories :many
SELECT
    icc.*,
    COUNT(icr.id) as resource_count
FROM information_center_categories icc
         LEFT JOIN information_center_resources icr ON icr.category_id = icc.id
GROUP BY icc.id, icc.icon, icc.name, icc.created_at, icc.updated_at
ORDER BY icc.name, icc.created_at DESC;

-- name: UpdateInformationCenterCategory :one
UPDATE information_center_categories
SET icon = $2, name = $3, updated_at = now()
WHERE id = $1
RETURNING *;

-- name: DeleteCategory :exec
DELETE FROM information_center_categories
WHERE id = $1;

-- name: CreateInformationCenterResource :one
INSERT INTO information_center_resources (category_id, title, description, type, filename)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: UpdateInformationCenterResource :one
UPDATE information_center_resources
SET title = $2, description = $3, type = $4, filename = $5, updated_at = now()
WHERE id = $1
RETURNING *;

-- name: DeleteResource :exec
DELETE FROM information_center_resources
WHERE id = $1;

-- name: ListInformationCenterResources :many
SELECT icr.*
FROM information_center_resources icr
         JOIN information_center_categories icc ON icc.id = icr.category_id
WHERE (NOT COALESCE(@has_search::boolean, false)
    OR CONCAT_WS(
               ' ',
               icr.title,
               icr.description
       ) ILIKE '%' || @search::text || '%'
    )
  AND (NOT COALESCE(@has_type::boolean, false)
    OR (
           icr.type = @type
           ))
  AND (
    (NOT COALESCE(@has_category_id::boolean, false)
        OR (
         icr.category_id = @category_id
         ))
    )
ORDER BY icr.created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountInformationCenterResources :one
SELECT COUNT(*) AS total
FROM information_center_resources icr
         JOIN information_center_categories icc ON icc.id = icr.category_id
WHERE (NOT COALESCE(@has_search::boolean, false)
    OR CONCAT_WS(
               ' ',
               icr.title,
               icr.description
       ) ILIKE '%' || @search::text || '%'
    )
  AND (NOT COALESCE(@has_type::boolean, false)
    OR (
           icr.type = @type
           ))
  AND (
    (NOT COALESCE(@has_category_id::boolean, false)
        OR (
         icr.category_id = @category_id
         ))
    );
