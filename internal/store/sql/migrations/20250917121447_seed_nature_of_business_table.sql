-- +goose Up
-- +goose StatementBegin
-- Top-level regulators
INSERT INTO nature_of_businesses (id, name, status,created_at, updated_at)
VALUES
    (gen_random_uuid(), 'SERVICES', 'ACTIVE', NOW(), NOW()),
    (gen_random_uuid(), 'CONSULTING', 'ACTIVE', NOW(), NOW()),
    (gen_random_uuid(), 'TRADING', 'ACTIVE', NOW(), NOW()),
    (gen_random_uuid(), 'PROFESSIONAL', 'ACTIVE', NOW(), NOW());
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM nature_of_businesses
WHERE name IN ('PROFESSIONAL','TRADING','CONSULTING','SERVICES');
-- +goose StatementEnd