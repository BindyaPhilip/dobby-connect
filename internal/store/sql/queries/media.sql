-- ============================================================
-- MEDIA COLLECTIONS
-- ============================================================

-- name: CreateMediaCollection :one
INSERT INTO media_collections (
    name,
    caption,feature_image
) VALUES (
             $1, $2, $3
         )
RETURNING *;


-- name: GetMediaCollectionByID :one
SELECT *
FROM media_collections
WHERE id = $1;

-- name: UpdateMediaCollection :one
UPDATE media_collections
SET
    name = $2,
    caption = $3,
    feature_image=$4,
    updated_at = now()
WHERE id = $1
RETURNING *;


-- name: DeleteMediaCollection :exec
DELETE FROM media_collections
WHERE id = $1;



-- ============================================================
-- MEDIA FILES (IMAGES / VIDEOS STORED IN MINIO)
-- ============================================================

-- name: AddMediaFile :exec
INSERT INTO media_files (
    collection_id,
    file_name,
    position
) VALUES (
             $1,
             $2,
             COALESCE($3, 0)
         );


-- name: GetMediaFileByID :one
SELECT *
FROM media_files
WHERE id = $1;


-- name: ListMediaFilesByCollection :many
SELECT *
FROM media_files
WHERE collection_id = $1
ORDER BY position ASC, created_at ASC;


-- name: UpdateMediaFile :one
UPDATE media_files
SET
    file_name = $2,
    position = $3,
    updated_at = now()
WHERE id = $1
RETURNING *;


-- name: DeleteMediaFile :exec
DELETE FROM media_files
WHERE id = $1;



-- ============================================================
-- UTILITIES / EXTRAS (VERY USEFUL)
-- ============================================================

-- name: CountMediaFilesInCollection :one
SELECT COUNT(*)
FROM media_files
WHERE collection_id = $1;


-- name: UpdateMediaFilePosition :exec
UPDATE media_files
SET
    position = $2,
    updated_at = now()
WHERE id = $1;


-- name: DeleteMediaFilesByCollection :exec
DELETE FROM media_files
WHERE collection_id = $1;


-- name: ListMediaCollections :many
SELECT *
FROM media_collections
WHERE (NOT COALESCE(@has_search::boolean, false)
    OR CONCAT_WS(
               ' ',
               name,caption
       ) ILIKE '%' || @search::text || '%'
    )
ORDER BY created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountMediaCollections :one
SELECT COUNT(*) AS total
FROM media_collections
WHERE (NOT COALESCE(@has_search::boolean, false)
    OR CONCAT_WS(
               ' ',
               name,caption
       ) ILIKE '%' || @search::text || '%'
          );