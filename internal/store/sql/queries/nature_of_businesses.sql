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
SELECT nob.*, c.description as classification
FROM nature_of_businesses nob
JOIN classifications c ON nob.classification_id = c.id
WHERE
     (NOT COALESCE(@has_search::boolean, false)
            OR nob.name ILIKE '%' || @search::text || '%'
     ) AND
    (NOT COALESCE(@has_classification_id::boolean, false)
        OR c.id = @classification_id
        )
ORDER BY nob.name;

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
