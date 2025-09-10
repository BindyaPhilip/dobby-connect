-- name: ListCategories :many
select * from  tour.categories 
limit $1 offset $2;

-- name: CreateCategory :one
insert into tour.categories (
  name, description
) values (
  @name, @description
) returning *;

-- name: UpdateCategoryByID :one
update tour.categories
set
  name = @name,
  description = @description
where
  id = @id returning *;

-- name: DeleteCategory :exec
delete from  tour.categories
where id = @id;

-- name: ListCategoryDocuments :many
select * from tour.category_documents
where category_id = @category_id
limit $1 offset $2 ;

-- name: CreateCategoryDocument :one
insert into tour.category_documents (
  category_id, identification
) values (
  @category_id, @identification
) returning * ;

-- name: UpdateCategoryDocumentByID :one
update tour.category_documents
   set category_id = @category_id,
  identification = @identification
where id = @id
returning * ;

-- name: DeleteCategoryDocument :exec
delete from tour.category_documents
where id = @id ;

-- name: GetCategoryById :one
SELECT * FROM tour.categories where id = $1 LIMIT 1;


