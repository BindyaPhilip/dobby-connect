-- +goose Up
-- +goose StatementBegin
DROP VIEW IF EXISTS registry_listing_view;
CREATE OR REPLACE VIEW registry_listing_view AS
SELECT
    r.id,
    r.registration_number,
    r.name,
    r.type,
    r.status,
    r.category,
    r.commencement_date,
    r.is_banking,
    r.street_address,
    r.date_of_effect,
    r.email,
    r.phone,
    r.created_at,
    r.updated_at,
    a.tracking_number,
    a.status AS application_status,
    c.id AS certificate_id,
    c.expiry_date AS certificate_expiry_date,
    CASE
        WHEN r.status = 'DE_REGISTERED' THEN 'InActive'
        WHEN c.id IS NOT NULL AND c.expiry_date >= CURRENT_DATE THEN 'Active'
        WHEN c.id IS NOT NULL THEN 'Expired'
        ELSE 'None'
        END AS certificate_status,
    CONCAT_WS(
            ' ',
            r.name,
            r.email,
            r.phone,
            r.street_address,
            r.category::text,
            r.registration_number,
            a.tracking_number
    ) AS search_field
FROM registry r
         JOIN applications a
              ON a.id = r.application_id
         LEFT JOIN LATERAL (
    SELECT id, expiry_date
    FROM certificates
    WHERE registry_id = r.id
    ORDER BY created_at DESC
    LIMIT 1
    ) c ON true;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP VIEW IF EXISTS registry_listing_view;
-- +goose StatementEnd
