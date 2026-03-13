-- name: GetServiceCostsByApplicationType :many
SELECT sc.*
FROM service_costs sc
         JOIN billable_services bs ON bs.service_cost_id = sc.id
where bs.application_type = $1
  AND (NOT COALESCE(@has_surcharge::boolean, false)
    OR (
           sc.is_surcharge = false
           ));

-- name: GetBillByTrackingNumber :one
SELECT b.*,
       a.status as application_status,
       ths.name as tax_head_name,
       ths.code as tax_head_code,
       a.tracking_number
from bills b
         JOIN tax_heads ths ON b.tax_head_id = ths.id
         JOIN applications a ON b.application_id = a.id
WHERE a.tracking_number = $1;

-- name: GetBillItemsByBillID :many
    SELECT * FROM bill_items WHERE bill_id=$1;

-- name: CreateBill :one
INSERT INTO bills(application_id, currency, rate,
                  tax_head_id)
VALUES ($1, $2, $3, $4)
RETURNING *;

-- name: CreateBillItem :one
INSERT INTO bill_items(bill_id,
                       name,
                       code,
                       quantity,
                       unit_cost)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: UpdateBillTotals :one
UPDATE bills set grand_total = $2 WHERE id= $1 RETURNING *;

-- name: DeleteBillItemsByBillID :exec
DELETE FROM bill_items WHERE bill_id = $1;
