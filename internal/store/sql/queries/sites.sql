-- name: ListSites :many
select * from tour.sites 
limit $1 offset $2;

-- name: CountSites :one
select count(*) from tour.sites;

-- name: CreateSite :one
insert into tour.sites (
  name, location_id, reserve_id
) values (
  @name, @location_id, @reserve_id
) returning *;

-- name: UpdateSiteByID :one
update
  tour.sites
set
  name = @name,
  location_id = @location_id,
  reserve_id = @reserve_id
where
  id = @id returning *;

-- name: DeleteSite :exec
delete from
  tour.sites
where
  id = @id;

-- name: GetSiteById :one
SELECT * FROM tour.sites where id = $1 LIMIT 1;

-- name: CountSitesByName :one
SELECT count(*) FROM tour.sites where name = $1;

-- name: GetSiteByName :one
SELECT * FROM tour.sites where name = $1 LIMIT 1;

-- name: UpdateSiteDescription :one
update tour.sites
set description = @description
where id = @id
    returning * ;