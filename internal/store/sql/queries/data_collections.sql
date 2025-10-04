-- name: ListDataCollections :many
SELECT
    id,
    scope,
    name,
    description,
    options,
    status,
    selection_type,
    created_at,
    updated_at
FROM data_collections
WHERE
    ($1::text = '' OR UPPER(name) LIKE '%' || UPPER($1::text) || '%'
        OR EXISTS (
            SELECT 1
            FROM jsonb_array_elements_text(options) AS opt
            WHERE UPPER(opt) LIKE '%' || UPPER($1) || '%'
        )
        )
  AND ($2::text = '' OR status = $2::text)
  AND ($3::text = '' OR scope = $3::text)
ORDER BY created_at DESC;

-- name: GetDataCollectionByID :one
SELECT
    id,
    name,
    scope,
    description,
    options,
    status,
    selection_type,
    created_at,
    updated_at
FROM data_collections
WHERE id = $1::uuid;

-- name: CreateDataCollection :one
INSERT INTO data_collections (
    name,
    description,
    options,
    status,
    selection_type,
    created_at,
    updated_at,
    scope
) VALUES (
             UPPER($1),
             $2,
             (
                 SELECT jsonb_agg(UPPER(value))
                 FROM jsonb_array_elements_text($3::jsonb) AS value
             ),
             $4,
             $5,
             now(),
             now(),
          $6
         )
ON CONFLICT (name) DO UPDATE
    SET
        description = EXCLUDED.description,
        options = (
            SELECT jsonb_agg(UPPER(value))
            FROM jsonb_array_elements_text(EXCLUDED.options) AS value
        ),
        status = EXCLUDED.status,
        selection_type = EXCLUDED.selection_type,
        updated_at = now()
RETURNING
    id,
    scope,
    name,
    description,
    options,
    status,
    selection_type,
    created_at,
    updated_at;
