-- name: UpsertApplicationPricing :one
INSERT INTO application_pricing (application_type, price)
VALUES ($1, $2)
ON CONFLICT (application_type)
    DO UPDATE SET price = excluded.price
RETURNING *;

-- name: GetApplicationPricingByApplicationType :one
SELECT price FROM application_pricing WHERE application_type = $1;