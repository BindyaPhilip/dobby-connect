-- name: CreateRegistry :one
INSERT INTO registry (user_id,
                      type,
                      name,
                      email,
                      phone,
                      nationality_id,
                      classification_id,
                      primary_regulator_id,
                      secondary_regulator_id,
                      is_banking,
                      village_id,
                      street_address,
                      category,
                      nature_of_business_id,
                      date_of_effect,
                      application_id,
                      status,
                      commencement_date)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16, $17, $18)
RETURNING *;

-- name: UpdateRegistryByID :one
UPDATE registry
SET name                   = $2,
    email                  = $3,
    phone                  = $4,
    classification_id      = $5,
    primary_regulator_id   = $6,
    is_banking             = $7,
    village_id             = $8,
    street_address         = $9,
    category               = $10,
    nature_of_business_id  = $11,
    application_id         = $12,
    status                 = $13,
    nationality_id         = $14,
    secondary_regulator_id = $15,
    updated_at             = CURRENT_TIMESTAMP
WHERE id = $1
RETURNING *;

-- name: ListRegistry :many
SELECT r.id,
       r.registration_number,
       r.name,
       r.type,
       r.status,
       r.category,
       r.commencement_date,
       r.is_banking,
       r.street_address,
       r.date_of_effect,
       a.tracking_number AS tracking_number,
       r.created_at,
       r.updated_at,
       CASE
           WHEN r.status = 'DE_REGISTERED' THEN 'InActive'
           WHEN c.id IS NOT NULL AND c.expiry_date >= CURRENT_DATE THEN 'Active'
           WHEN c.id IS NOT NULL THEN 'Expired'
           ELSE 'None'
           END           AS certificate_status
FROM registry r
         JOIN applications a ON a.id = r.application_id
         LEFT JOIN LATERAL (
    SELECT id, expiry_date
    FROM certificates
    WHERE registry_id = r.id
    ORDER BY created_at DESC
    LIMIT 1
    ) c ON true
WHERE (
    $1::text = '' OR
    CONCAT_WS(
            ' ',
            r.name,
            r.email,
            r.phone,
            r.street_address,
            r.category,
            r.registration_number,
            a.tracking_number
    ) ILIKE '%' || $1::text || '%'
    )
  AND ($2::text = '' OR a.status = $2::text)
  AND ($3::timestamp = '0001-01-01 00:00:00' OR r.created_at >= $3::timestamp)
  AND ($4::timestamp = '0001-01-01 00:00:00' OR r.created_at <= $4::timestamp)
ORDER BY
    -- Default certificate-status priority sort when no explicit column requested
    CASE
        WHEN @sort_column::text = '' THEN
            CASE
                WHEN r.status = 'DE_REGISTERED' THEN 3
                WHEN c.id IS NOT NULL AND c.expiry_date >= CURRENT_DATE THEN 1
                WHEN c.id IS NOT NULL THEN 2
                ELSE 3
                END
        END ASC NULLS LAST,
    -- Text columns ASC
    CASE WHEN @sort_column = 'name' AND @sort_order != 'desc' THEN r.name END ASC NULLS LAST,
    CASE
        WHEN @sort_column = 'registrationNumber' AND @sort_order != 'desc'
            THEN r.registration_number END ASC NULLS LAST,
    CASE WHEN @sort_column = 'email' AND @sort_order != 'desc' THEN r.email END ASC NULLS LAST,
    CASE WHEN @sort_column = 'phone' AND @sort_order != 'desc' THEN r.phone END ASC NULLS LAST,
    CASE WHEN @sort_column = 'status' AND @sort_order != 'desc' THEN r.status::text END ASC NULLS LAST,
    CASE
        WHEN @sort_column = 'certificateStatus' AND @sort_order != 'desc' THEN
            CASE
                WHEN r.status = 'DE_REGISTERED' THEN 'InActive'
                WHEN c.id IS NOT NULL AND c.expiry_date >= CURRENT_DATE THEN 'Active'
                WHEN c.id IS NOT NULL THEN 'Expired'
                ELSE 'None'
                END
        END ASC NULLS LAST,
    -- Text columns DESC
    CASE WHEN @sort_column = 'name' AND @sort_order = 'desc' THEN r.name END DESC NULLS LAST,
    CASE
        WHEN @sort_column = 'registrationNumber' AND @sort_order = 'desc'
            THEN r.registration_number END DESC NULLS LAST,
    CASE WHEN @sort_column = 'email' AND @sort_order = 'desc' THEN r.email END DESC NULLS LAST,
    CASE WHEN @sort_column = 'phone' AND @sort_order = 'desc' THEN r.phone END DESC NULLS LAST,
    CASE WHEN @sort_column = 'status' AND @sort_order = 'desc' THEN r.status::text END DESC NULLS LAST,
    CASE
        WHEN @sort_column = 'certificateStatus' AND @sort_order = 'desc' THEN
            CASE
                WHEN r.status = 'DE_REGISTERED' THEN 'InActive'
                WHEN c.id IS NOT NULL AND c.expiry_date >= CURRENT_DATE THEN 'Active'
                WHEN c.id IS NOT NULL THEN 'Expired'
                ELSE 'None'
                END
        END DESC NULLS LAST,
    -- Timestamp columns ASC
    CASE WHEN @sort_column = 'dateOfEffect' AND @sort_order != 'desc' THEN r.date_of_effect END ASC NULLS LAST,
    CASE WHEN @sort_column = 'commencementDate' AND @sort_order != 'desc' THEN r.commencement_date END ASC NULLS LAST,
    CASE WHEN @sort_column = 'createdAt' AND @sort_order != 'desc' THEN r.created_at END ASC NULLS LAST,
    -- Timestamp columns DESC
    CASE WHEN @sort_column = 'dateOfEffect' AND @sort_order = 'desc' THEN r.date_of_effect END DESC NULLS LAST,
    CASE WHEN @sort_column = 'commencementDate' AND @sort_order = 'desc' THEN r.commencement_date END DESC NULLS LAST,
    CASE WHEN @sort_column = 'createdAt' AND @sort_order = 'desc' THEN r.created_at END DESC NULLS LAST,
    -- Fallback
    r.created_at DESC
LIMIT $5::int OFFSET $6::int;

-- name: UpdateRegistryName :one
UPDATE registry
SET name = $1
WHERE id = $2
RETURNING id;

-- name: UpdateRegistryStatus :one
UPDATE registry
SET status = $2
WHERE id = $1
RETURNING id;

-- name: ListRegistryCount :one
SELECT COUNT(*) AS total
FROM registry r
         JOIN applications a ON a.id = r.application_id
WHERE (
    $1::text = '' OR
    CONCAT_WS(
            ' ',
            r.name,
            r.email,
            r.phone,
            r.street_address,
            r.category,
            a.tracking_number,
            r.registration_number
    ) ILIKE '%' || $1::text || '%'
    )
  AND ($2::text = '' OR a.status = $2::text)
  AND ($3::timestamp = '0001-01-01 00:00:00' OR r.created_at >= $3::timestamp)
  AND ($4::timestamp = '0001-01-01 00:00:00' OR r.created_at <= $4::timestamp);

-- name: GetRegistryEntityByUserId :one
SELECT r.*, a.tracking_number
FROM registry r
JOIN applications a ON r.application_id = a.id
WHERE r.user_id = $1;

-- name: GetRegistryEntityById :one
SELECT r.*, c.description as classification, rg.name as regulator_name
FROM registry r
         JOIN classifications c ON c.id = r.classification_id
         JOIN regulators rg ON rg.id = r.primary_regulator_id
WHERE r.id = $1;

-- name: GetRegistryByRegistrationNumber :one
SELECT *
FROM registry
WHERE registration_number = $1;

-- name: GetRegistryByDateAndRegistrationNumber :one
SELECT *
FROM registry
WHERE DATE(date_of_effect) = $1::DATE
  AND registration_number = TRIM($2);

-- name: VListRegistry :many
SELECT v.id,
       v.registration_number,
       v.name,
       v.type,
       v.status,
       v.category,
       v.commencement_date,
       v.is_banking,
       v.street_address,
       v.date_of_effect,
       v.tracking_number,
       v.created_at,
       v.updated_at,
       v.certificate_status
FROM registry_listing_view v
WHERE (
    $1::text = '' OR
    v.search_field ILIKE '%' || $1::text || '%'
    )
  AND ($2::text = '' OR v.application_status = $2::text)
  AND ($3::timestamp = '0001-01-01 00:00:00' OR v.created_at >= $3::timestamp)
  AND ($4::timestamp = '0001-01-01 00:00:00' OR v.created_at <= $4::timestamp)
ORDER BY
    CASE WHEN LOWER($5::text) = 'asc' THEN v.created_at END ASC,
    CASE WHEN LOWER($5::text) = 'desc' THEN v.created_at END DESC,
    v.created_at DESC
LIMIT $6::int OFFSET $7::int;

-- name: VListRegistryCount :one
SELECT COUNT(*) AS total
FROM registry_listing_view v
WHERE (
    $1::text = '' OR
    v.search_field ILIKE '%' || $1::text || '%'
    )
  AND ($2::text = '' OR v.application_status = $2::text)
  AND ($3::timestamp = '0001-01-01 00:00:00' OR v.created_at >= $3::timestamp)
  AND ($4::timestamp = '0001-01-01 00:00:00' OR v.created_at <= $4::timestamp);

