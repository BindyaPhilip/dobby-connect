-- queries/news.sql

-- name: CreateNewsCategory :one
INSERT INTO news_categories (name)
VALUES ($1)
RETURNING *;

-- name: GetNewsCategory :one
SELECT *
FROM news_categories
WHERE id = $1
LIMIT 1;

-- name: ListNewsCategories :many
SELECT nc.*,
       COUNT(icr.id) as articles_count
FROM news_categories nc
         LEFT JOIN news_articles icr ON icr.category_id = nc.id
GROUP BY nc.id, nc.name, nc.created_at, nc.updated_at
ORDER BY nc.name, nc.created_at DESC;

-- name: UpdateNewsCategory :one
UPDATE news_categories
SET name       = $2,
    updated_at = now()
WHERE id = $1
RETURNING *;

-- name: DeleteNewsCategory :exec
DELETE
FROM news_categories
WHERE id = $1;

-- name: CreateNewsArticle :one
INSERT INTO news_articles (category_id, author_id, author_name,title, short_description, featured_image, body)
VALUES ($1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: UpdateNewsArticle :one
UPDATE news_articles
SET category_id=$2,
    author_id=$3,
    author_name=$4,
    title=$5,
    short_description=$6,
    featured_image=$7,
    body=$8,
    updated_at  = now()
WHERE id = $1
RETURNING *;

-- name: DeleteArticle :exec
DELETE
FROM news_articles
WHERE id = $1;

-- name: ListNewsArticles :many
SELECT icr.*
FROM news_articles icr
         JOIN news_categories nc ON nc.id = icr.category_id
WHERE (NOT COALESCE(@has_search::boolean, false)
    OR CONCAT_WS(
               ' ',
               icr.title,
               icr.short_description
       ) ILIKE '%' || @search::text || '%'
    )
  AND (
    (NOT COALESCE(@has_category_id::boolean, false)
        OR (
         icr.category_id = @category_id
         ))
    )
ORDER BY icr.created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountNewsArticles :one
SELECT COUNT(*) AS total
FROM news_articles icr
         JOIN news_categories nc ON nc.id = icr.category_id
WHERE (NOT COALESCE(@has_search::boolean, false)
    OR CONCAT_WS(
               ' ',
               icr.title,
               icr.short_description
       ) ILIKE '%' || @search::text || '%'
    )
  AND (
    (NOT COALESCE(@has_category_id::boolean, false)
        OR (
         icr.category_id = @category_id
         ))
    );
