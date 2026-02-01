-- name: CreateCertificate :one
INSERT INTO certificates (registry_id,
                          user_id,
                          application_id,
                          issue_date,
                          expiry_date)
VALUES ($1, $2, $3, $4, $5)
RETURNING *;

-- name: GetCertificateByID :one
SELECT r.name              as name,
       r.registration_number,
       r.commencement_date as registration_date,
       a.tracking_number      trackingNumber,
       l.*
FROM certificates l
         JOIN registry r ON l.registry_id = r.id
         JOIN applications a ON a.id = l.application_id
WHERE l.id = $1;

-- name: GetActiveCertificateByRegistryID :one
SELECT *
FROM certificates
WHERE registry_id = $1
  AND CURRENT_DATE BETWEEN issue_date AND expiry_date
LIMIT 1;

-- name: GetLastCertificateByRegistryID :one
SELECT r.name              as name,
       r.registration_number,
       r.is_banking,
       r.commencement_date as registration_date,
       l.*
FROM certificates l
         JOIN registry r ON l.registry_id = r.id
WHERE r.id = $1
ORDER BY l.created_at DESC
LIMIT 1;


-- name: GetLastCertificateByUserID :one
SELECT r.name              as name,
       r.registration_number,
       r.is_banking,
       r.commencement_date as registration_date,
       l.*
FROM certificates l
         JOIN registry r ON l.registry_id = r.id
WHERE l.user_id = $1
ORDER BY l.created_at DESC
LIMIT 1;

-- name: GetCertificateByApplicationID :one
SELECT r.name              as name,
       r.registration_number,
       r.is_banking,
       r.commencement_date as registration_date,
       l.*
FROM certificates l
         JOIN registry r ON l.registry_id = r.id
WHERE l.application_id = $1
ORDER BY l.created_at DESC
LIMIT 1;

-- name: GetCertificateByRegistrationNumber :one
SELECT r.name              as name,
       r.registration_number,
       r.commencement_date as registration_date,
       c.*
FROM certificates c
         JOIN registry r ON c.registry_id = r.id
WHERE r.registration_number = $1
ORDER BY c.created_at DESC
LIMIT 1;

-- name: GetCertificatesByRegistryID :many
SELECT *
FROM certificates
WHERE registry_id = $1
ORDER BY created_at DESC;

-- name: UpdateCertificateExpiry :one
UPDATE certificates
SET expiry_date = $2,
    updated_at  = now()
WHERE id = $1
RETURNING *;

-- name: UpdateCertificateFileName :one
UPDATE certificates
SET fileName   = $2,
    updated_at = now()
WHERE id = $1
RETURNING *;


-- name: GetExpiringCertificates :many
SELECT *
FROM certificates
WHERE expiry_date BETWEEN $1 AND $2
ORDER BY expiry_date ASC;


-- name: ListCertificate :many
SELECT r.name as name,
       r.is_banking,
       r.registration_number,
       l.*
FROM certificates l
         JOIN registry r ON l.registry_id = r.id
WHERE (
    @search::text = '' OR
    CONCAT_WS(
            ' ',
            r.phone,
            r.street_address,
            r.category,
            r.registration_number,
            r.email,
            r.name
    ) ILIKE '%' || @search::text || '%'
    )
  AND (
    (NOT COALESCE(@has_user_id::boolean, false)
        OR (
         l.user_id = @user_id
         ))
    )
  AND (@start_date::timestamp = '0001-01-01 00:00:00' OR r.created_at >= @start_date::timestamp)
  AND (@end_date::timestamp = '0001-01-01 00:00:00' OR r.created_at <= @end_date::timestamp)
ORDER BY l.created_at DESC
LIMIT $1 OFFSET $2;

-- name: ListCertificateCount :one
SELECT COUNT(*) AS total
FROM certificates l
         JOIN registry r ON l.registry_id = r.id
WHERE (
    @search::text = '' OR
    CONCAT_WS(
            ' ',
            r.phone,
            r.street_address,
            r.category,
            r.registration_number,
            r.email,
            r.name
    ) ILIKE '%' || @search::text || '%'
    )
  AND (
    (NOT COALESCE(@has_user_id::boolean, false)
        OR (
         l.user_id = @user_id
         ))
    )
  AND (@start_date::timestamp = '0001-01-01 00:00:00' OR r.created_at >= @start_date::timestamp)
  AND (@end_date::timestamp = '0001-01-01 00:00:00' OR r.created_at <= @end_date::timestamp);
