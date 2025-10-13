-- name: CreateRegistration :one
INSERT INTO registrations (
    application_id,
                           type,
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
             $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11
         )
RETURNING
    id,
    application_id,
    type,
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

-- name: UpsertRegistration :one
INSERT INTO registrations (
    application_id,
    type,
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
             $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11
         )
ON CONFLICT (application_id) DO UPDATE
    SET
        type = EXCLUDED.type,
        email = EXCLUDED.email,
        phone = EXCLUDED.phone,
        classification_id = EXCLUDED.classification_id,
        primary_regulator_id = EXCLUDED.primary_regulator_id,
        is_banking = EXCLUDED.is_banking,
        village_id = EXCLUDED.village_id,
        street_address = EXCLUDED.street_address,
        category = EXCLUDED.category,
        nature_of_business_id = EXCLUDED.nature_of_business_id,
        updated_at = now()
RETURNING
    id,
    application_id,
    type,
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
    r.id AS id,
    a.id AS application_id,
    r.email,
    r.type,
    r.phone,
    r.classification_id,
    r.primary_regulator_id,
    r.is_banking,
    r.village_id,
    r.street_address,
    r.category,
    r.nature_of_business_id,
    r.updated_at AS business_updated_at,
    a.tracking_number,
    a.type AS application_type,
    a.status AS application_status,
    a.created_at AS application_created_at,
    a.updated_at AS application_updated_at
FROM registrations r
         JOIN applications a ON a.id = r.application_id
WHERE (
          $1::text IS NULL OR
          CONCAT_WS(
                  ' ',
                  r.email,
                  r.phone,
                  r.street_address,
                  r.category,
                  a.tracking_number,
                  a.type,
                  a.status
          ) ILIKE '%' || $1::text || '%'
          )
  AND ($2::text = '' OR a.status = $2::text)
  AND ($3::timestamp = '0001-01-01 00:00:00' OR a.created_at >= $3::timestamp)
  AND ($4::timestamp = '0001-01-01 00:00:00' OR a.created_at <= $4::timestamp)
ORDER BY a.created_at DESC
LIMIT $5::int OFFSET $6::int;

-- name: ListRegistrationsCount :one
SELECT COUNT(*) AS total
FROM registrations r
         JOIN applications a ON a.id = r.application_id
WHERE (
          $1::text IS NULL OR
          CONCAT_WS(
                  ' ',
                  r.email,
                  r.phone,
                  r.street_address,
                  r.category,
                  a.tracking_number,
                  a.type,
                  a.status
          ) ILIKE '%' || $1::text || '%'
          )
  AND ($2::text = '' OR a.status = $2::text)
  AND ($3::timestamp = '0001-01-01 00:00:00' OR a.created_at >= $3::timestamp)
  AND ($4::timestamp = '0001-01-01 00:00:00' OR a.created_at <= $4::timestamp);

-- name: GetRegistrationByTrackingNumber :one
SELECT
    r.id AS id,
    a.id AS application_id,
    r.email,
    r.type,
    r.phone,
    r.classification_id,
    r.primary_regulator_id,
    r.is_banking,
    r.village_id,
    r.street_address,
    r.category,
    r.nature_of_business_id,
    r.updated_at AS business_updated_at,
    a.tracking_number,
    a.type AS application_type,
    a.status AS application_status,
    a.created_at AS application_created_at,
    a.updated_at AS application_updated_at
FROM registrations r
         JOIN applications a ON a.id = r.application_id
WHERE a.tracking_number = $1::text;

-- name: GetRegistrationByApplicationID :one
SELECT
    r.id AS id,
    a.id AS application_id,
    r.email,
    r.type,
    r.phone,
    r.classification_id,
    r.primary_regulator_id,
    r.is_banking,
    r.village_id,
    r.street_address,
    r.category,
    r.nature_of_business_id,
    r.updated_at AS business_updated_at,
    a.tracking_number,
    a.type AS application_type,
    a.status AS application_status,
    a.created_at AS application_created_at,
    a.updated_at AS application_updated_at
FROM registrations r
         JOIN applications a ON a.id = r.application_id
WHERE a.id = $1::uuid;