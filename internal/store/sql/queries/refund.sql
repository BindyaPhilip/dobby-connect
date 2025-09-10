-- name: CountBookingRefunds :one
select count(*) from tour.bookings_refund;

-- name: CountBookingRefundsByReference :one
select count(*) from tour.bookings_refund where reference = $1;

-- name: CreateBookingRefund :one
insert into tour.bookings_refund (
    reference, booking_id, tourist_id, invoice_id, transaction_id, prn, amount, currency_id, reason, remarks
) values (
    @reference, @booking_id, @tourist_id, @invoice_id, @transaction_id, @prn, @amount, @currency_id, @reason, @remarks
) returning * ;

-- name: CountBookingRefundsWithFilter :one
SELECT COUNT(*) from tour.bookings_refund b
where b.reference ilike concat('%', @reference::varchar, '%')
  and (
    (sqlc.narg('start_date')::DATE IS NULL OR b.created_at >= sqlc.narg('start_date')::DATE + INTERVAL '1 day')
    AND
    (sqlc.narg('end_date')::DATE IS NULL OR b.created_at < (sqlc.narg('end_date')::DATE + INTERVAL '1 day'))
  )
  and b.status ilike concat('%', @status::varchar, '%');

-- name: ListBookingRefundsWithFilter :many
select * from tour.bookings_refund b
where b.reference ilike concat('%', @reference::varchar, '%')
  and (
    (sqlc.narg('start_date')::DATE IS NULL OR b.created_at >= sqlc.narg('start_date')::DATE + INTERVAL '1 day')
    AND
    (sqlc.narg('end_date')::DATE IS NULL OR b.created_at < (sqlc.narg('end_date')::DATE + INTERVAL '1 day'))
  )
  and b.status ilike concat('%', @status::varchar, '%')
order by b.created_at desc
    limit $1 offset $2;

-- name: GetBookingRefundById :one
select * from tour.bookings_refund where id = $1 LIMIT 1;

-- name: UpdateBookingRefundStatus :one
update tour.bookings_refund
set status = @status, remarks = @remarks, level = @level
where id = @id
    returning * ;

-- name: CreateBookingRefundLog :one
insert into tour.bookings_refund_logs (
    refund_id, remarks, status, action_by
) values (
    @refund_id, @remarks, @status, @action_by
) returning * ;