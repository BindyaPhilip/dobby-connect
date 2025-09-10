-- name: ListBookings :many
select * from tour.bookings ORDER BY created_at DESC limit $1 offset $2 ;

-- name: CountBookings :one
select count(*) from tour.bookings;

-- name: CreateBooking :one
insert into tour.bookings (
    reference, visit_date, site_id, activity_id, slot_id, visitors, fee, total_fee, currency_id, contact_email, contact_phone, status, tour_operator_id, tin
) values (
    @reference, @visit_date, @site_id, @activity_id, @slot_id, @visitors, @fee, @total_fee, @currency_id, @contact_email, @contact_phone, @status, @tour_operator_id, @tin
) returning * ;

-- name: GetBookingById :one
SELECT * FROM tour.bookings where id = $1 LIMIT 1;

-- name: UpdateBookingByID :one
update tour.bookings
set total_fee = @total_fee
where id = @id
    returning * ;

-- name: UpdateBookingStatus :one
update tour.bookings
set status = @status
where id = @id
    returning * ;

-- name: UpdateBookingSlotAndVisitDate :one
update tour.bookings
set visit_date = @visit_date, slot_id = @slot_id
where id = @id
    returning * ;

-- name: UpdateBookingVisitors :one
update tour.bookings
set visitors = @visitors
where id = @id
    returning * ;

-- name: CreateBookingTourist :one
insert into tour.booking_tourists (
    person_id, booking_id, email, visitor_category_id, visitor_type, amount, currency_id
) values (
    @person_id, @booking_id, @email, @visitor_category_id, @visitor_type, @amount, @currency_id
) returning * ;

-- name: UpdateBookingTourist :one
update tour.booking_tourists
set person_id = @person_id, booking_id = @booking_id, email = @email, visitor_type = @visitor_type
where id = @id
  returning * ;

-- name: UpdateBookingTouristStatus :one
update tour.booking_tourists
set status = @status
where id = @id
    returning * ;

-- name: CountBookingTouristByBookingId :one
SELECT COUNT(*) FROM tour.booking_tourists where booking_id = $1;

-- name: CountBookingTouristByBookingIdAndStatus :one
SELECT COUNT(*) FROM tour.booking_tourists where booking_id = $1 AND status = $2;

-- name: GetBookingTouristByBookingId :many
SELECT * FROM tour.booking_tourists where booking_id = $1;

-- name: GetBookingTouristById :one
SELECT * FROM tour.booking_tourists where id = $1;

-- name: ListBookingsBYReference :many
SELECT * FROM tour.bookings where reference LIKE '%' || $1 || '%' ;

-- name: CountBookingsByReference :one
select count(*) from tour.bookings where reference = $1;

-- name: FindBookingByReference :one
select * from tour.bookings where reference = $1 LIMIT 1;

-- name: CountBookingOtp :one
select count(*) from tour.bookings_otp;

-- name: GetBookingOtp :one
select * from tour.bookings_otp where otp = $1 AND token = $2 AND action_type = $3 LIMIT 1;

-- name: CreateBookingOTP :one
insert into tour.bookings_otp (
    booking_id, action_type, otp, email, token, expires_at
) values (
    @booking_id, @action_type, @otp, @email, @token, @expires_at
) returning * ;

-- name: CountBookingsWithFilter :one
SELECT COUNT(*) from tour.bookings b
where b.reference ilike concat('%', @reference::varchar, '%')
  and (
    (sqlc.narg('start_date')::DATE IS NULL OR b.visit_date >= sqlc.narg('start_date')::DATE)
    and
    (sqlc.narg('end_date')::DATE IS NULL OR b.visit_date <= sqlc.narg('end_date')::DATE)
  )
  and b.status ilike concat('%', @status::varchar, '%')
  and (sqlc.narg('site_id')::uuid is null or b.site_id = sqlc.narg('site_id')::uuid)
  and (sqlc.narg('activity_id')::uuid is null or b.activity_id = sqlc.narg('activity_id')::uuid);

-- name: ListBookingsWithFilter :many
select * from tour.bookings b
where b.reference ilike concat('%', @reference::varchar, '%')
  and (
    (sqlc.narg('start_date')::DATE IS NULL OR b.visit_date >= sqlc.narg('start_date')::DATE)
    and
    (sqlc.narg('end_date')::DATE IS NULL OR b.visit_date <= sqlc.narg('end_date')::DATE)
  )
  and b.status ilike concat('%', @status::varchar, '%')
  and (sqlc.narg('site_id')::uuid is null or b.site_id = sqlc.narg('site_id')::uuid)
  and (sqlc.narg('activity_id')::uuid is null or b.activity_id = sqlc.narg('activity_id')::uuid)
order by created_at desc
  limit $1 offset $2;


-- name: FindBookingByStatus :many
select * from tour.bookings
where status = $1 order by created_at desc limit $2;

-- name: CountOperatorBookingsWithFilter :one
SELECT COUNT(*) from tour.bookings b
where b.tour_operator_id = $1
  and b.reference ilike concat('%', @reference::varchar, '%')
  and (
    (sqlc.narg('start_date')::DATE IS NULL OR b.visit_date >= sqlc.narg('start_date')::DATE)
    and
    (sqlc.narg('end_date')::DATE IS NULL OR b.visit_date <= sqlc.narg('end_date')::DATE)
  )
  and b.status ilike concat('%', @status::varchar, '%')
  and (sqlc.narg('site_id')::uuid is null or b.site_id = sqlc.narg('site_id')::uuid)
  and (sqlc.narg('activity_id')::uuid is null or b.activity_id = sqlc.narg('activity_id')::uuid);

-- name: ListOperatorBookingsWithFilter :many
select * from tour.bookings b
where b.tour_operator_id = $1
  and b.reference ilike concat('%', @reference::varchar, '%')
  and (
    (sqlc.narg('start_date')::DATE IS NULL OR b.visit_date >= sqlc.narg('start_date')::DATE)
    and
    (sqlc.narg('end_date')::DATE IS NULL OR b.visit_date <= sqlc.narg('end_date')::DATE)
  )
  and b.status ilike concat('%', @status::varchar, '%')
  and (sqlc.narg('site_id')::uuid is null or b.site_id = sqlc.narg('site_id')::uuid)
  and (sqlc.narg('activity_id')::uuid is null or b.activity_id = sqlc.narg('activity_id')::uuid)
order by created_at desc
    limit $2 offset $3;

-- name: UpdateBookingTouristPrn :one
update tour.booking_tourists
set prn = @prn
where id = @id
    returning * ;
