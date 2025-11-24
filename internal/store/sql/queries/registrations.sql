-- name: CreateRegistration :one
INSERT INTO registrations (application_id,
                           type,
                           email,
                           phone,
                           classification_id,
                           primary_regulator_id,
                           is_banking,
                           village_id,
                           street_address,
                           category,
                           nature_of_business_id)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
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
INSERT INTO registrations (application_id,
                           type,
                           email,
                           phone,
                           classification_id,
                           primary_regulator_id,
                           is_banking,
                           village_id,
                           street_address,
                           category,
                           nature_of_business_id)
VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
ON CONFLICT (application_id) DO UPDATE
    SET type                  = EXCLUDED.type,
        email                 = EXCLUDED.email,
        phone                 = EXCLUDED.phone,
        classification_id     = EXCLUDED.classification_id,
        primary_regulator_id  = EXCLUDED.primary_regulator_id,
        is_banking            = EXCLUDED.is_banking,
        village_id            = EXCLUDED.village_id,
        street_address        = EXCLUDED.street_address,
        category              = EXCLUDED.category,
        nature_of_business_id = EXCLUDED.nature_of_business_id,
        updated_at            = now()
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

-- name: UpdateRegistrationDataSources :exec
UPDATE registrations
SET data_sources     = $2,
    other_description=$3
WHERE id = $1;

-- name: ListRegistrations :many
SELECT r.id         AS id,
       a.id         AS application_id,
       CASE
           WHEN r.type = 'INDIVIDUAL' THEN i.first_name || ' ' || i.last_name
           WHEN r.type = 'ENTITY' THEN e.organisation_name
           END      AS name,
       ARRAY_AGG(DISTINCT ac.name) FILTER (WHERE ac.name IS NOT NULL) AS handlers,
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
       a.type       AS application_type,
       a.status     AS application_status,
       a.created_at AS application_created_at,
       a.updated_at AS application_updated_at
FROM registrations r
         JOIN applications a ON a.id = r.application_id
         LEFT JOIN entity_basic_details e ON e.registration_id = r.id AND r.type = 'ENTITY'
         LEFT JOIN individual_basic_details i ON i.registration_id = r.id AND r.type = 'INDIVIDUAL'
         LEFT JOIN application_task_queue atq ON atq.application_id = r.application_id
         LEFT JOIN auth.user_profiles ac ON ac.user_id = atq.to_user_id

WHERE (NOT COALESCE(@has_search::boolean, false)
    OR CONCAT_WS(
               ' ',
               CASE
                   WHEN r.type = 'INDIVIDUAL' THEN i.first_name || ' ' || i.last_name
                   WHEN r.type = 'ENTITY' THEN e.organisation_name
                   END,
               r.email,
               r.phone,
               r.street_address,
               r.category,
               a.tracking_number,
               a.type,
               a.status
       ) ILIKE '%' || @search::text || '%'
    )
  AND (NOT COALESCE(@has_type::boolean, false)
    OR (
           a.type = @type
           ))
  AND (
    (NOT COALESCE(@has_status::boolean, false)
        OR (
         a.status = @status
         ))
    )
  AND (
    (NOT COALESCE(@has_user_id::boolean, false)
        OR (
         a.user_id = @user_id
         ))
    )
  AND (@start_date::timestamp = '0001-01-01 00:00:00' OR r.created_at >= @start_date::timestamp)
  AND (@end_date::timestamp = '0001-01-01 00:00:00' OR r.created_at <= @end_date::timestamp)
GROUP BY
    r.id,
    a.id,
    a.tracking_number,
    a.type,
    a.status,
    a.created_at,
    a.updated_at,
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
    r.updated_at,
    -- Handle the conditional name column
    CASE
        WHEN r.type = 'INDIVIDUAL' THEN i.first_name || ' ' || i.last_name
        WHEN r.type = 'ENTITY' THEN e.organisation_name
        END
ORDER BY a.created_at DESC
LIMIT $1 OFFSET $2;

-- name: ListRegistrationsCount :one
SELECT COUNT(*) AS total
FROM registrations r
         JOIN applications a ON a.id = r.application_id
WHERE (NOT COALESCE(@has_search::boolean, false)
    OR CONCAT_WS(
               ' ',
               r.email,
               r.phone,
               r.street_address,
               r.category,
               a.tracking_number,
               a.type,
               a.status
       ) ILIKE '%' || @search::text || '%'
    )
  AND (NOT COALESCE(@has_type::boolean, false)
    OR (
           a.type = @type
           ))
  AND (
    (NOT COALESCE(@has_status::boolean, false)
        OR (
         a.status = @status
         ))
    )
  AND (
    (NOT COALESCE(@has_user_id::boolean, false)
        OR (
         a.user_id = @user_id
         ))
    )
  AND (@start_date::timestamp = '0001-01-01 00:00:00' OR r.created_at >= @start_date::timestamp)
  AND (@end_date::timestamp = '0001-01-01 00:00:00' OR r.created_at <= @end_date::timestamp)
GROUP BY
    r.id,
    a.id,
    a.tracking_number,
    a.type,
    a.status,
    a.created_at,
    a.updated_at,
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
    r.updated_at,
    -- Handle the conditional name column
    CASE
        WHEN r.type = 'INDIVIDUAL' THEN i.first_name || ' ' || i.last_name
        WHEN r.type = 'ENTITY' THEN e.organisation_name
        END;
-- name: GetRegistrationByTrackingNumber :one
SELECT r.id           AS id,
       a.id           AS application_id,
       CASE
           WHEN r.type = 'INDIVIDUAL' THEN i.first_name || ' ' || i.last_name
           WHEN r.type = 'ENTITY' THEN e.organisation_name
           END        AS name,
       CASE
           WHEN r.type = 'INDIVIDUAL' THEN i.id_number
           WHEN r.type = 'ENTITY' THEN e.registration_number
           END        AS registration_number,
       r.email,
       r.type,
       r.phone,
       r.data_sources,
       r.other_description,
       r.classification_id,
       cl.description as classification,
       r.primary_regulator_id,
       rg.name        as primary_regulator_name,
       r.is_banking,
       r.village_id,
       au.name        as village,
       r.street_address,
       r.category,
       r.nature_of_business_id,
       nob.name       as nature_of_business,
       r.updated_at   AS business_updated_at,
       a.tracking_number,
       a.type         AS application_type,
       a.status       AS application_status,
       a.created_at   AS application_created_at,
       a.updated_at   AS application_updated_at
FROM registrations r
         JOIN applications a ON a.id = r.application_id
         JOIN regulators rg ON rg.id = r.primary_regulator_id
         JOIN classifications cl ON cl.id = r.classification_id
         JOIN nature_of_businesses nob ON nob.id = r.nature_of_business_id
         JOIN admin_units au ON au.id = r.village_id
         LEFT JOIN entity_basic_details e ON e.registration_id = r.id AND r.type = 'ENTITY'
         LEFT JOIN individual_basic_details i ON i.registration_id = r.id AND r.type = 'INDIVIDUAL'
WHERE a.tracking_number = $1::text;

-- name: GetRegistrationByApplicationID :one
SELECT r.id           AS id,
       a.id           AS application_id,
       CASE
           WHEN r.type = 'INDIVIDUAL' THEN i.first_name || ' ' || i.last_name
           WHEN r.type = 'ENTITY' THEN e.organisation_name
           END        AS name,
       CASE
           WHEN r.type = 'INDIVIDUAL' THEN i.id_number
           WHEN r.type = 'ENTITY' THEN e.registration_number
           END        AS registration_number,
       r.email,
       r.type,
       r.phone,
       r.data_sources,
       r.other_description,
       r.classification_id,
       cl.description as classification,
       r.primary_regulator_id,
       rg.name        as primary_regulator_name,
       r.is_banking,
       r.village_id,
       au.name        as village,
       r.street_address,
       r.category,
       r.nature_of_business_id,
       nob.name       as nature_of_business,
       r.updated_at   AS business_updated_at,
       a.tracking_number,
       a.type         AS application_type,
       a.status       AS application_status,
       a.created_at   AS application_created_at,
       a.updated_at   AS application_updated_at
FROM registrations r
         JOIN applications a ON a.id = r.application_id
         JOIN regulators rg ON rg.id = r.primary_regulator_id
         JOIN classifications cl ON cl.id = r.classification_id
         JOIN nature_of_businesses nob ON nob.id = r.nature_of_business_id
         JOIN admin_units au ON au.id = r.village_id
         LEFT JOIN entity_basic_details e ON e.registration_id = r.id AND r.type = 'ENTITY'
         LEFT JOIN individual_basic_details i ON i.registration_id = r.id AND r.type = 'INDIVIDUAL'
WHERE a.id = $1;