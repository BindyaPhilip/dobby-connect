-- name: CreateLicense :one
INSERT INTO licenses (registry_id,
                      user_id,
                      application_id,
                      license_number,
                      issue_date,
                      expiry_date)
VALUES ($1, $2,$3, $4, $5, $6)
RETURNING *;

-- name: GetLicenseByID :one
SELECT r.name as name,
       r.registration_number,
       r.commencement_date as registration_date,
       a.tracking_number trackingNumber,
       l.*
FROM licenses l
         JOIN registry r ON l.registry_id = r.id
         JOIN applications a ON a.id = l.application_id
WHERE l.id = $1;

-- name: GetActiveLicenseByRegistryID :one
SELECT *
FROM licenses
WHERE registry_id = $1
  AND CURRENT_DATE BETWEEN issue_date AND expiry_date
LIMIT 1;

-- name: GetLastLicenseByRegistryID :one
SELECT r.name as name,
       r.registration_number,
       r.is_banking,
       r.commencement_date as registration_date,
       l.*
FROM licenses l
         JOIN registry r ON l.registry_id = r.id
WHERE r.id = $1 ORDER BY l.created_at DESC LIMIT 1;


-- name: GetLastLicenseByUserID :one
SELECT r.name as name,
       r.registration_number,
       r.is_banking,
       r.commencement_date as registration_date,
       l.*
FROM licenses l
         JOIN registry r ON l.registry_id = r.id
WHERE l.user_id = $1 ORDER BY l.created_at DESC LIMIT 1;

-- name: GetLicenseByApplicationID :one
SELECT r.name as name,
       r.registration_number,
       r.is_banking,
       r.commencement_date as registration_date,
       l.*
FROM licenses l
         JOIN registry r ON l.registry_id = r.id
WHERE l.application_id = $1 ORDER BY l.created_at DESC LIMIT 1;

-- name: GetLicenseByLicenseNumber :one
SELECT r.name as name,
       r.registration_number,
       r.commencement_date as registration_date,
       l.*
FROM licenses l
         JOIN registry r ON l.registry_id = r.id
WHERE l.license_number = $1 ORDER BY l.created_at DESC LIMIT 1;

-- name: GetLicensesByRegistryID :many
SELECT *
FROM licenses
WHERE registry_id = $1
ORDER BY created_at DESC;

-- name: UpdateLicenseExpiry :one
UPDATE licenses
SET expiry_date = $2,
    updated_at  = now()
WHERE id = $1
RETURNING *;

-- name: UpdateLicenseFileName :one
UPDATE licenses
SET fileName   = $2,
    updated_at = now()
WHERE id = $1
RETURNING *;


-- name: GetExpiringLicenses :many
SELECT *
FROM licenses
WHERE expiry_date BETWEEN $1 AND $2
ORDER BY expiry_date ASC;


-- name: ListLicense :many
SELECT
    r.name as name,
    r.is_banking,
    r.registration_number,
    l.*
FROM licenses l
         JOIN registry r ON l.registry_id = r.id
WHERE (
    @search::text = '' OR
    CONCAT_WS(
            ' ',
            l.license_number,
            r.phone,
            r.street_address,
            r.category,
            r.registration_number,
            r.email,
            r.name
    ) ILIKE '%' || @search::text || '%'
    )
  AND(
    (NOT COALESCE(@has_user_id::boolean, false)
        OR (
         l.user_id = @user_id
         ))
    )
  AND (@start_date::timestamp = '0001-01-01 00:00:00' OR r.created_at >= @start_date::timestamp)
  AND (@end_date::timestamp = '0001-01-01 00:00:00' OR r.created_at <= @end_date::timestamp)
ORDER BY l.created_at DESC
LIMIT $1 OFFSET $2;

-- name: ListLicenseCount :one
SELECT COUNT(*) AS total
FROM licenses l
         JOIN registry r ON l.registry_id = r.id
WHERE (
    @search::text = '' OR
    CONCAT_WS(
            ' ',
            l.license_number,
            r.phone,
            r.street_address,
            r.category,
            r.registration_number,
            r.email,
            r.name
    ) ILIKE '%' || @search::text || '%'
    )
  AND(
    (NOT COALESCE(@has_user_id::boolean, false)
        OR (
         l.user_id = @user_id
         ))
    )
  AND (@start_date::timestamp = '0001-01-01 00:00:00' OR r.created_at >= @start_date::timestamp)
  AND (@end_date::timestamp = '0001-01-01 00:00:00' OR r.created_at <= @end_date::timestamp);
