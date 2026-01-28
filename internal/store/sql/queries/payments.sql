-- name: CreatePayment :one
INSERT INTO payments (application_id, msisdn, prn, amount, transaction_id, payment_method, status, tracking_number) VALUES (
  $1, $2, $3, $4, $5, $6, $7, $8)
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

-- name: ListPayments :many
SELECT * FROM payments ORDER BY created_at DESC LIMIT $1 OFFSET $2;

-- name: FindPaymentByApplicationId :one
SELECT * FROM payments WHERE application_id = $1 ORDER BY created_at DESC
LIMIT 1;
