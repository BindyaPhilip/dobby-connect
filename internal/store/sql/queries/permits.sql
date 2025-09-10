-- name: ListPermits :many
select * from tour.permits
limit $1 offset $2 ;

-- name: CreatePermit :one
insert into tour.permits (
    booking_id, tourist_booking_id, permit_number, ref_number, visitor_name, visit_date, visit_category, nationality, visitor_id_type, eco_tourism_site, product, visit_duration, total_fee_paid, description
) values (
    @booking_id, @tourist_booking_id, @permit_number, @ref_number, @visitor_name, @visit_date, @visit_category, @nationality, @visitor_id_type, @eco_tourism_site, @product, @visit_duration, @total_fee_paid, @description
) returning * ;

-- name: UpdatePermitByID :one
update tour.permits
   set file_name = @file_name
where id = @id
returning * ;

-- name: UpdatePermitStatus :one
update tour.permits
set status = @status
where tourist_booking_id = @tourist_booking_id
    returning * ;

-- name: DeletePermit :exec
delete from tour.permits
where id = @id ;

-- name: CountPermits :one
select count(*) from tour.permits;

-- name: CountPermitsByPermitNumber :one
select count(*) from tour.permits where permit_number = $1;

-- name: CountPermitByTouristID :one
select count(*) from tour.permits where tourist_booking_id = $1;

-- name: GetPermitByTouristID :one
select * from tour.permits where tourist_booking_id = $1 LIMIT 1;

-- name: GetPermitByPermitNumber :one
select * from tour.permits where permit_number = $1 LIMIT 1;

-- name: ListPermitHistories :many
select * from tour.permit_histories
where permit_id = @permit_id
limit $1 offset $2 ;

-- name: CreatePermitHistory :one
insert into tour.permit_histories (
  person_id, permit_id, change_reason
) values (
  @person_id, @permit_id, @change_reason
) returning * ;

-- name: DeletePermitHistory :exec
delete from tour.permit_histories
where id = @id ;
