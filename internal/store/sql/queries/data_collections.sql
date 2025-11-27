-- name: ListDataCollections :many
SELECT *
FROM data_collections
WHERE (NOT COALESCE(@has_search::boolean, false)
    OR CONCAT_WS(
               ' ',
               name) ILIKE '%' || @search::text || '%'
    )
  AND (NOT COALESCE(@has_scope::boolean, false)
    OR (
           scope = @scope
           ))
  AND (NOT COALESCE(@has_status::boolean, false)
    OR (
           status = @status
           ))
ORDER BY scope, position;

-- name: GetDataCollectionByID :one
SELECT *
FROM data_collections
WHERE id = $1::uuid;

-- name: CreateDataCollection :one
INSERT INTO data_collections (name,
                              description,
                              options,
                              status,
                              position,
                              scope,
                              selection_type,
                              created_at,
                              updated_at)
VALUES (UPPER($1),
        $2,
        (SELECT jsonb_agg(UPPER(value))
         FROM jsonb_array_elements_text($3::jsonb) AS value),
        COALESCE($4, 'ACTIVE'),
        $5,
        $6,
        $7,
        now(),
        now())
RETURNING *;

-- name: UpdateDataCollection :one
UPDATE data_collections
SET name          = UPPER($2),
    description   = $3,
    options       = (SELECT jsonb_agg(UPPER(value))
                     FROM jsonb_array_elements_text($4::jsonb) AS value),
    status=COALESCE($5, 'ACTIVE'),
    position=$6,
    scope=$7,
    selection_type=$8
WHERE id = $1
RETURNING *;

-- name: DeleteDataCollectionById :exec
DELETE
FROM data_collections
WHERE id = $1;

-- name: UpdateDataCollectionStatusById :one
UPDATE data_collections
SET status=$2
WHERE id = $1
RETURNING *;