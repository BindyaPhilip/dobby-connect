-- name: CreateClassification :one
INSERT INTO classifications (description, code, parent_id, status)
VALUES ($1, $2, $3, COALESCE($4, 'ACTIVE'))
RETURNING *;


-- name: UpdateClassification :one
UPDATE classifications
SET description        = $2,
    code = $3,
    status = COALESCE($4, 'ACTIVE'),
    parent_id   = $5
WHERE id = $1
RETURNING *;

-- -- name: ListClassifications :many
-- SELECT *
-- FROM classifications
-- WHERE
--     (NOT @has_parent_id OR parent_id = @parent_id)
--   AND
--     (NOT @has_status OR status = @status)
-- ORDER BY description;
-- name: ListClassifications :many
SELECT *
FROM public.classifications c
WHERE
    (
        CASE
            WHEN @parent_id::uuid = '00000000-0000-0000-0000-000000000000'::uuid
                THEN c.parent_id IS NULL
            ELSE c.parent_id = @parent_id
            END
        )
  AND
    (@status::text = '' OR c.status = @status);

-- name: GetRootClassification :one
    SELECT * FROM classifications WHERE parent_id IS NULL LIMIT 1;


-- name: GetClassificationById :one
SELECT *
FROM classifications
WHERE id = $1
LIMIT 1;

-- name: DeleteClassificationById :exec
DELETE
FROM classifications
WHERE id = $1;

-- name: TruncateTableClassifications :exec
TRUNCATE TABLE nitaupdpo.public.classifications CASCADE;