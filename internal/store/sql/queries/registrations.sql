-- name: CreateRegistration :one
INSERT INTO registrations (
    application_id,
    email,
    phone,
    classification_id,
    primary_regulator_id,
    is_banking,
    village_id,
    street_address,
    category,
    nature_of_business_id
) VALUES (
             $1, $2, $3, $4, $5, $6, $7, $8, $9, $10
         )
RETURNING
    id,
    application_id,
    email,
    phone,
    classification_id,
    primary_regulator_id,
    is_banking,
    village_id,
    street_address,
    category,
    nature_of_business_id,
    updated_at;

-- name: ListRegistrations :many
SELECT
    b.id AS business_id,
    a.id AS application_id,
    b.email,
    b.phone,
    b.classification_id,
    b.primary_regulator_id,
    b.is_banking,
    b.village_id,
    b.street_address,
    b.category,
    b.nature_of_business_id,
    b.updated_at AS business_updated_at,
    a.tracking_number,
    a.type AS application_type,
    a.status AS application_status,
    a.created_at AS application_created_at,
    a.updated_at AS application_updated_at
FROM registrations b
         JOIN applications a ON a.id = b.application_id
WHERE (
          $1::text IS NULL OR
          CONCAT_WS(
                  ' ',
                  b.email,
                  b.phone,
                  b.street_address,
                  b.category,
                  a.tracking_number,
                  a.type,
                  a.status
          ) ILIKE '%' || $1::text || '%'
          )
  AND ($2::timestamp = '0001-01-01 00:00:00' OR a.created_at >= $2::timestamp)
  AND ($3::timestamp = '0001-01-01 00:00:00' OR a.created_at <= $3::timestamp)
ORDER BY a.created_at DESC
LIMIT $4::int OFFSET $5::int;

-- name: ListRegistrationsCount :one
SELECT COUNT(*) AS total
FROM registrations b
         JOIN applications a ON a.id = b.application_id
WHERE (
          $1::text IS NULL OR
          CONCAT_WS(
                  ' ',
                  b.email,
                  b.phone,
                  b.street_address,
                  b.category,
                  a.tracking_number,
                  a.type,
                  a.status
          ) ILIKE '%' || $1::text || '%'
          )
  AND ($2::timestamp = '0001-01-01 00:00:00' OR a.created_at >= $2::timestamp)
  AND ($3::timestamp = '0001-01-01 00:00:00' OR a.created_at <= $3::timestamp);

-- name: GetRegistrationByTrackingNumber :one
SELECT
    r.id,
    r.email,
    r.phone,
    a.id AS application_id,
    a.tracking_number,
    a.type AS application_type,
    a.status AS application_status,
    a.created_at AS application_created_at,
    a.updated_at AS application_updated_at
FROM registrations r
         JOIN applications a ON a.id = r.application_id
WHERE a.tracking_number = $1::text;