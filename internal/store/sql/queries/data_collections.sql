-- name: ListDataCollections :many
SELECT *
FROM data_collections
WHERE ($1::text = '' OR UPPER(name) LIKE '%' || UPPER($1::text) || '%'
    OR EXISTS (SELECT 1
               FROM jsonb_array_elements_text(options) AS opt
               WHERE UPPER(opt) LIKE '%' || UPPER($1) || '%')
    )
  AND ($2::text = '' OR status = $2::text)
  AND ($3::text = '' OR scope = $3::text)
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
        $4,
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
    status=$5,
    position=$6,
    scope=$7,
    selection_type=$8
WHERE id = $1
RETURNING *;
