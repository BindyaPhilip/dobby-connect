-- name: UpsertServiceCost :one
INSERT INTO service_costs (name, code, currency, amount, is_surcharge)
VALUES ($1, $2, $3, $4, $5)
ON CONFLICT (code) DO UPDATE
    SET name         = EXCLUDED.name,
        currency     = EXCLUDED.currency,
        amount       = EXCLUDED.amount,
        is_surcharge = EXCLUDED.is_surcharge,
        updated_at   = NOW()
RETURNING *;

-- name: ListServiceCosts :many
SELECT *
FROM service_costs
WHERE (NOT COALESCE(@has_search::boolean, false)
    OR CONCAT_WS(' ', name, code, currency) ILIKE '%' || @search::text || '%')
ORDER BY name;

-- name: GetServiceCostById :one
SELECT *
FROM service_costs
WHERE id = $1;

-- name: DeleteServiceCostById :exec
DELETE
FROM service_costs
WHERE id = $1;

-- name: UpsertBillableService :one
INSERT INTO billable_services (application_type, service_cost_id)
VALUES ($1, $2)
ON CONFLICT (application_type, service_cost_id) DO UPDATE
    SET updated_at = NOW()
RETURNING *;

-- name: ListBillableServices :many
SELECT bs.id,
       bs.application_type,
       bs.service_cost_id,
       bs.created_at,
       bs.updated_at,
       sc.name        AS service_cost_name,
       sc.code        AS service_cost_code,
       sc.amount,
       sc.currency,
       sc.is_surcharge
FROM billable_services bs
         JOIN service_costs sc ON bs.service_cost_id = sc.id
-- WHERE (NOT COALESCE(@has_application_type::boolean, false)
--     OR bs.application_type = @application_type)
ORDER BY bs.created_at DESC;

-- name: GetBillableServiceById :one
SELECT *
FROM billable_services
WHERE id = $1;

-- name: DeleteBillableServiceById :exec
DELETE
FROM billable_services
WHERE id = $1;
