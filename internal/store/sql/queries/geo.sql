-- name: GetAdminUnitById :one
SELECT * FROM geo.places where id = $1 LIMIT 1;

-- name: ListAdminUnitsByTypeId :many
select * from geo.places WHERE type_id = $1 
limit $2 offset $3;

-- name: ListDistricts :many
select p.* from geo.places p
  join geo.types t on p.type_id = t.id
  join geo.countries c on p.country_id = c.id
where c.a2 = 'UG' and t.name = 'DISTRICT'
limit $1 offset $2;

-- name: CountTotalDistricts :one
select count(1) from geo.places p
join geo.types t on p.type_id = t.id
join geo.countries c on p.country_id = c.id
where c.a2 = 'UG' and t.name = 'DISTRICT';

-- name: GetAdminUnitTypeByName :one
SELECT * FROM geo.types where name = $1 LIMIT 1;

-- name: ListCountries :many
select * from geo.countries;

-- name: GetCountryById :one
SELECT * FROM geo.countries where id = $1 LIMIT 1;

-- name: GetCountryByName :one
SELECT * FROM geo.countries where name = $1 LIMIT 1;
