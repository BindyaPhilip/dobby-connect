-- +goose Up
-- +goose StatementBegin
ALTER TABLE registry ADD COLUMN pdpo_registration_number VARCHAR(20) NOT NULL DEFAULT '';
UPDATE registry
SET pdpo_registration_number = (
    SELECT license_number
    FROM licenses
    WHERE licenses.registry_id = registry.id
    ORDER BY created_at DESC
    LIMIT 1
)
WHERE EXISTS (
    SELECT 1
    FROM licenses
    WHERE licenses.registry_id = registry.id
);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE registry DROP COLUMN pdpo_registration_number;
-- +goose StatementEnd
