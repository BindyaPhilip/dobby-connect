-- name: ListActivities :many
select * from tour.activities
limit $1 offset $2 ;

-- name: CountActivities :one
select count(*) from tour.activities;

-- name: CreateActivity :one
insert into tour.activities (
  name
) values (
  @name
) returning * ;

-- name: UpdateActivityByID :one
update tour.activities
   set name = @name
where id = @id
returning * ;

-- name: UpdateActivityDescription :one
update tour.activities
set description = @description
where id = @id
    returning * ;

-- name: DeleteActivity :exec
delete from tour.activities
where id = @id ;

-- name: ListActivityFees :many
select * from tour.activity_fees
where activity_id = @activity_id
limit $1 offset $2 ;

-- name: CreateActivityFee :one
insert into tour.activity_fees (
  activity_id, tourist_category_id, site_id, currency_id, amount
) values (
  @activity_id, @tourist_category_id, @site_id, @currency_id, @amount
) returning * ;

-- name: UpdateActivityFeeByID :one
update tour.activity_fees
   set activity_id = @activity_id,
       tourist_category_id = @tourist_category_id,
       site_id = @site_id,
       currency_id = @currency_id,
       amount = @amount
where id = @id
returning * ;

-- name: CountActivityFeesBySiteIdActivityIdAndCategoryId :one
SELECT count(*) FROM tour.activity_fees WHERE site_id = $1 AND activity_id = $2 AND tourist_category_id = $3;

-- name: GetActivityFeesBySiteIdActivityIdAndCategoryId :one
SELECT * FROM tour.activity_fees WHERE site_id = $1 AND activity_id = $2 AND tourist_category_id = $3 LIMIT 1;

-- name: DeleteActivityFee :exec
delete from tour.activity_fees
where id = @id ;

-- name: ListActivityPermitSlots :many
select * from tour.activity_permit_slots
where activity_id = @activity_id
limit $1 offset $2 ;

-- name: CreateActivityPermitSlots :one
insert into tour.activity_permit_slots (
  time_block, description, site_id, activity_id, daily_permit_limit, age_limit
) values (
  @time_block, @description, @site_id, @activity_id, @daily_permit_limit, @age_limit
) returning * ;

-- name: UpdateActivityPermitSlotsByID :one
update tour.activity_permit_slots
   set time_block = @time_block,
       description = @description,
       site_id = @site_id,
       activity_id = @activity_id,
       daily_permit_limit = @daily_permit_limit,
       age_limit = @age_limit
where id = @id
returning * ;

-- name: DeleteActivityPermitSlots :exec
delete from tour.activity_permit_slots
where id = @id ;

-- name: GetActivityById :one
SELECT * FROM tour.activities where id = $1 LIMIT 1;

-- name: CountActivityByName :one
SELECT count(*) FROM tour.activities where name = $1;

-- name: GetActivityByName :one
SELECT * FROM tour.activities where name = $1 LIMIT 1;

-- name: GetActivityFeesBySiteId :many
SELECT DISTINCT activity_id FROM tour.activity_fees WHERE site_id = $1;

-- name: CountActivityFeesById :one
SELECT COUNT(*) FROM tour.activity_fees WHERE id = $1;

-- name: GetActivityFeesById :one
SELECT * FROM tour.activity_fees WHERE id = $1;

-- name: GetActivityFeesBySiteIdAndActivityId :many
SELECT * FROM tour.activity_fees WHERE site_id = $1 AND activity_id = $2;

-- name: GetActivitySlotsBySiteId :many
SELECT DISTINCT activity_id FROM tour.activity_permit_slots WHERE site_id = $1;

-- name: GetActivitySlotsBySiteIdAndActivityId :many
SELECT * FROM tour.activity_permit_slots WHERE site_id = $1 AND activity_id = $2;

-- name: GetActivitySlotId :one
SELECT * FROM tour.activity_permit_slots WHERE id = $1 LIMIT 1;

-- name: CountTotalVisitorsByDate :one
SELECT count(*) FROM tour.bookings WHERE site_id = $1 AND activity_id = $2 AND visit_date = $3 AND slot_id = $4;

-- name: GetTotalVisitorsByDate :one
SELECT SUM(visitors) AS total FROM tour.bookings WHERE site_id = $1 AND activity_id = $2 AND visit_date = $3 AND slot_id = $4;