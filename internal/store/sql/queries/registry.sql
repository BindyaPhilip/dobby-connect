-- name: CreateRegistry :one
INSERT INTO registry (
    registration_number,
                      type,
    name,
    email,
    phone,
    classification_id,
    primary_regulator_id,
    is_banking,
    village_id,
    street_address,
    category,
    nature_of_business_id,
    date_of_effect,
    application_id,
    status,
    commencement_date
) VALUES (
             $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14, $15, $16
         ) RETURNING *;
