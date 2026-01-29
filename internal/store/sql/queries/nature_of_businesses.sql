-- name: CreateNatureOfBusiness :one
INSERT INTO nature_of_businesses (name, classification_id)
VALUES ($1, $2)
RETURNING *;

-- name: UpdateNatureOfBusiness :one
UPDATE nature_of_businesses
SET name = $2, status = $3,classification_id=$4
WHERE id = $1
RETURNING *;

-- name: ListNatureOfBusinesses :many
SELECT
    id,
    name,
    status,
    classification_id,
    created_at,
    updated_at
FROM nature_of_businesses
WHERE
     (NOT COALESCE(@has_search::boolean, false)
            OR name ILIKE '%' || @search::text || '%'
     ) AND
    (NOT COALESCE(@has_classification_id::boolean, false)
        OR classification_id = @classification_id
        )
ORDER BY name;

-- name: GetNatureOfBusinessById :one
SELECT
    id,
    name,
    status,
    created_at,
    updated_at
FROM nature_of_businesses
WHERE id = $1
LIMIT 1;

-- name: DeleteNatureOfBusinessById :exec
DELETE FROM nature_of_businesses where id = $1;
