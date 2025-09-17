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