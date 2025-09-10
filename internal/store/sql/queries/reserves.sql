-- name: ListReserves :many
select * from tour.reserves 
limit $1 offset $2;

-- name: CreateReserve :one
insert into tour.reserves (
  name, type, coordinates, area, description
) values (
  @name, @type, @coordinates, @area, @description
) returning *;

-- name: UpdateReserveByID :one
update
  tour.reserves
set
  name = @name,
  type = @type, 
  coordinates = @coordinates, 
  area = @area, 
  description = @description
where
  id = @id returning *;

-- name: DeleteReserve :exec
delete from
  tour.reserves
where
  id = @id;

-- name: CountReserves :one
SELECT count(*) FROM tour.reserves;

-- name: CountReservesByName :one
SELECT count(*) FROM tour.reserves where name = $1;

-- name: GetReserveById :one
SELECT * FROM tour.reserves where id = $1 LIMIT 1;

-- name: GetReserveByName :one
SELECT * FROM tour.reserves where name = $1 LIMIT 1;

-- name: UpdateReserveDescription :one
update tour.reserves
set description = @description
where id = @id
    returning * ;