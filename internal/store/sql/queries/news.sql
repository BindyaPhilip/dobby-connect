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
INSERT INTO news_articles (category_id, author_name,title, short_description, featured_image, body,is_published,published_at)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
RETURNING *;

-- name: UpdateNewsArticle :one
UPDATE news_articles
SET category_id=$2,
    author_name=$3,
    title=$4,
    short_description=$5,
    featured_image=$6,
    body=$7,
    is_published=$8,
    published_at=$9,
    updated_at  = now()
WHERE id = $1
RETURNING *;


-- name: PublishNewsArticle :one
UPDATE news_articles
SET is_published = TRUE,
    published_at = now(),
    updated_at = now()
WHERE id = $1
RETURNING *;

-- name: UnpublishNewsArticle :one
UPDATE news_articles
SET is_published = FALSE,
    published_at = NULL,
    updated_at = now()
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
WHERE (NOT COALESCE(@has_search::boolean, FALSE)
    OR CONCAT_WS(' ', icr.title, icr.short_description) ILIKE '%' || @search::text || '%')
  AND ((NOT COALESCE(@has_category_id::boolean, FALSE))
    OR (icr.category_id = @category_id))
  AND ((NOT COALESCE(@has_is_published::boolean, FALSE))
    OR (icr.is_published = @is_published::boolean))
ORDER BY icr.created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountNewsArticles :one
SELECT COUNT(*) AS total
FROM news_articles icr
         JOIN news_categories nc ON nc.id = icr.category_id
WHERE (NOT COALESCE(@has_search::boolean, FALSE)
    OR CONCAT_WS(' ', icr.title, icr.short_description) ILIKE '%' || @search::text || '%')
  AND ((NOT COALESCE(@has_category_id::boolean, FALSE))
    OR (icr.category_id = @category_id))
  AND ((NOT COALESCE(@has_is_published::boolean, FALSE))
    OR (icr.is_published = @is_published::boolean));
