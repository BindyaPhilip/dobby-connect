-- name: CountInvoices :one
select count(*) from tour.bookings_invoice;

-- name: CountInvoicesByInvoiceNo :one
select count(*) from tour.bookings_invoice where invoice_no = $1;

-- name: CreateBookingInvoice :one
insert into tour.bookings_invoice (
    booking_id, invoice_no, sub_total, tax_total, discount_total, grand_total, currency_id, payment_method, msisdn, status
) values (
    @booking_id, @invoice_no, @sub_total, @tax_total, @discount_total, @grand_total, @currency_id, @payment_method, @msisdn, @status
) returning * ;

-- name: GetBookingInvoiceByBookingId :one
select * from tour.bookings_invoice where booking_id = $1 LIMIT 1;

-- name: CreateBookingInvoiceItem :one
insert into tour.bookings_invoice_item (
    invoice_id, booking_id, booking_tourist_id, amount, currency_id, status
) values (
             @invoice_id, @booking_id, @booking_tourist_id, @amount, @currency_id, @status
         ) returning * ;

-- name: GetBookingInvoiceItemById :one
select * from tour.bookings_invoice_item where id = $1 LIMIT 1;

-- name: ListBookingTransactions :many
select * from tour.bookings_transaction ORDER BY created_at DESC limit $1 offset $2 ;

-- name: CountBookingTransactions :one
select count(*) from tour.bookings_transaction;

-- name: CountBookingTransactionsByReference :one
select count(*) from tour.bookings_transaction where reference = $1;

-- name: CreateBookingTransaction :one
insert into tour.bookings_transaction (
    invoice_id, booking_id, booking_tourist_id, reference, description, sub_total, tax_total, discount_total, grand_total, currency_id, status, prn
) values (
    @invoice_id, @booking_id, @booking_tourist_id, @reference, @description, @sub_total, @tax_total, @discount_total, @grand_total, @currency_id, @status, @prn
) returning * ;

-- name: CountBookingInvoicesWithFilter :one
select COUNT(*) from tour.bookings_invoice i, tour.bookings b
where i.booking_id = b.id
  and b.reference ilike concat('%', @reference::varchar, '%')
  and (
    (sqlc.narg('start_date')::DATE IS NULL OR b.created_at >= sqlc.narg('start_date')::DATE + INTERVAL '1 day')
    AND
    (sqlc.narg('end_date')::DATE IS NULL OR b.created_at < (sqlc.narg('end_date')::DATE + INTERVAL '1 day'))
  )
  and i.status ilike concat('%', @status::varchar, '%');

-- name: ListBookingInvoicesWithFilter :many
select i.id, i.booking_id, i.invoice_no, i.sub_total, i.tax_total, i.discount_total, i.grand_total, i.currency_id, i.status, i.remarks, i.payment_method, i.msisdn, i.created_at, i.updated_at, b.reference as booking_reference
from tour.bookings_invoice i, tour.bookings b
where i.booking_id = b.id
  and b.reference ilike concat('%', @reference::varchar, '%')
  and (
    (sqlc.narg('start_date')::DATE IS NULL OR b.created_at >= sqlc.narg('start_date')::DATE + INTERVAL '1 day')
    AND
    (sqlc.narg('end_date')::DATE IS NULL OR b.created_at < (sqlc.narg('end_date')::DATE + INTERVAL '1 day'))
  )
  and i.status ilike concat('%', @status::varchar, '%')
order by i.created_at desc
    limit $1 offset $2;

-- name: CountBookingTransactionByInvoiceId :one
select count(*) from tour.bookings_transaction where invoice_id = $1 AND status = $2 ;

-- name: GetBookingTransactionsByInvoiceId :many
select * from tour.bookings_transaction where invoice_id = $1;

-- name: UpdateBookingTransaction :one
update tour.bookings_transaction
set description = @description, sub_total = @sub_total, tax_total = @tax_total, discount_total = @discount_total, grand_total = @grand_total, currency_id = @currency_id
where id = @id
    returning * ;

-- name: FindBookingInvoiceByStatus :many
select * from tour.bookings_invoice
where status = $1 and payment_method != 'VISA' and payment_method != 'MASTERCARD' and payment_method != 'WALLET' order by created_at desc limit $2;

-- name: UpdateBookingTransactionStatus :one
update tour.bookings_transaction set status = $1, remarks = $2
where id = $3
returning *;

-- name: UpdateBookingTransactionStatusByInvoiceId :one
update tour.bookings_transaction set status = $1, remarks = $2
where invoice_id = $3
    returning *;

-- name: UpdateBookingInvoiceStatus :one
update tour.bookings_invoice set status  = $1, remarks = $2
where id = $3
returning *;

-- name: GetBookingInvoiceByInvoiceID :one
select * from tour.bookings_invoice where id = $1 LIMIT 1;

-- name: UpdateTourBookingStatus :one
update tour.bookings set status = $1
where id = $2
returning *;

-- name: UpdateBookingInvoiceExternalReference :one
update tour.bookings_invoice set external_reference = $1
where id = $2
returning *;

-- name: UpdateBookingTransactionPRN :one
update tour.bookings_transaction set prn = $1
where id = $2
returning *;

-- name: GetNumberOfBookingTransactionsByInvoiceID :one
select count(*) from tour.bookings_transaction where invoice_id = $1;

-- name: GetNumberOfCompletedBookingTransactionsByInvoiceID :one
select count(*) from tour.bookings_transaction where invoice_id = $1 and status = 'COMPLETED';


-- name: GetBookingTransactionByTouristID :one
select * from tour.bookings_transaction where booking_tourist_id = $1 LIMIT 1;

-- name: CountBookingTransactionsByTouristID :one
select count(*) from tour.bookings_transaction where booking_tourist_id = $1;

-- name: UpdateBookingInvoicePRN :one
update tour.bookings_invoice set prn = $1
where id = $2
returning *;

-- name: GetBookingTransactionByID :one
select * from tour.bookings_transaction where id = $1 LIMIT 1;

-- name: UpdateBookingTransactionPRNStatus :one
update tour.bookings_transaction set prn_status = @prn_status
where id = @id
returning *;

-- name: FindPendingCardBookingInvoiceByStatus :many
select * from tour.bookings_invoice
where status = $1 and payment_method != 'MobileMoney' and payment_method != 'AirtelMoney' order by created_at desc limit $2;


-- name: GetCompletedBookingTransactionByTouristID :one
select * from tour.bookings_transaction where status = 'COMPLETED' and booking_tourist_id = $1 and (prn_status = 'PENDING' OR prn_status IS NULL) LIMIT 1;

-- name: FindCompletedBookingTransactionByTouristID :one
select * from tour.bookings_transaction where booking_tourist_id = $1 AND status = 'COMPLETED' LIMIT 1;

-- name: CountCompletedBookingTransactionsByTouristID :one
select count(*) from tour.bookings_transaction where booking_tourist_id = $1 AND status = 'COMPLETED';
