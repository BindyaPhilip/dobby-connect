-- name: CreatePayment :one
INSERT INTO payments (application_id, msisdn, prn, amount, transaction_id, payment_method, status) VALUES (
  $1, $2, $3, $4, $5, $6, $7)
RETURNING *;

-- name: ExistsPaymentByPrn :one
    SELECT EXISTS(SELECT 1 FROM payments WHERE prn = $1);

-- name: FindPaymentsByStatus :many
SELECT * FROM payments WHERE status = $1 ORDER BY created_at DESC LIMIT $2;

-- name: FindPendingPayments :many
SELECT * FROM payments WHERE status = 'SENT' OR status='PENDING' ORDER BY created_at DESC LIMIT $1;

-- name: FindPaymentByTransactionId :one
SELECT * FROM payments WHERE transaction_id = $1 ORDER BY created_at DESC LIMIT 1;

-- name: UpdatePaymentStatus :one
UPDATE payments SET status = $1, reason = $2 WHERE id = $3
RETURNING *;

-- name: UpdatePaymentMnoTransaction :one
UPDATE payments SET mno_transaction_id = $1 WHERE id = $2
RETURNING *;

-- name: UpdatePaymentStatusAndMnoTx :one
UPDATE payments SET status= $2, mno_transaction_id = $3 WHERE id = $1
RETURNING *;

-- name: FindPaymentByApplicationId :one
SELECT * FROM payments WHERE application_id = $1 ORDER BY created_at DESC
LIMIT 1;


-- name: ListPayments :many
SELECT p.*, a.tracking_number
FROM payments p
join applications a on a.id = p.application_id
WHERE (NOT COALESCE(@has_search::boolean, false)
    OR CONCAT_WS(
               ' ',
               a.tracking_number,p.msisdn,p.prn
       ) ILIKE '%' || @search::text || '%'
    )
  AND (
    (NOT COALESCE(@has_status::boolean, false)
        OR (
         p.status = @status
         ))
    )

  AND (@start_date::timestamp = '0001-01-01 00:00:00' OR p.created_at >= @start_date::timestamp)
  AND (@end_date::timestamp = '0001-01-01 00:00:00' OR p.created_at <= @end_date::timestamp)
ORDER BY p.created_at DESC
LIMIT $1 OFFSET $2;

-- name: CountPayments :one
SELECT COUNT(*) AS total
FROM payments p
         join applications a on a.id = p.application_id
WHERE (NOT COALESCE(@has_search::boolean, false)
    OR CONCAT_WS(
               ' ',
               a.tracking_number,p.msisdn,p.prn
       ) ILIKE '%' || @search::text || '%'
    )
  AND (NOT COALESCE(@has_status::boolean, false)
        OR (
         p.status = @status
         ))
  AND (@start_date::timestamp = '0001-01-01 00:00:00' OR p.created_at >= @start_date::timestamp)
  AND (@end_date::timestamp = '0001-01-01 00:00:00' OR p.created_at <= @end_date::timestamp);

-- name: ListPendingBankPayments :many
SELECT id, application_id, prn, msisdn, amount, transaction_id, payment_method, status, created_at
FROM payments
WHERE payment_method = 'BANK'
  AND status = 'PENDING'
ORDER BY created_at ASC
LIMIT $1 OFFSET $2;

-- name: UpdatePendingStatusIfPending :one
UPDATE payments 
SET status = $1, reason = $2, updated_at = NOW()
WHERE id = $3
  AND status = 'PENDING'
RETURNING id;