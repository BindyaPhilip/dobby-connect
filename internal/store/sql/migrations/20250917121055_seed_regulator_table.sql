-- +goose Up
-- +goose StatementBegin
-- Top-level regulators
INSERT INTO regulators (id, name, status,created_at, updated_at)
VALUES
    (gen_random_uuid(), 'BANK OF UGANDA', 'ACTIVE', NOW(), NOW()),
    (gen_random_uuid(), 'INSURANCE REGULATORY AUTHORITY', 'ACTIVE', NOW(), NOW()),
    (gen_random_uuid(), 'CAPITAL MARKETS AUTHORITY', 'ACTIVE', NOW(), NOW()),
    (gen_random_uuid(), 'UNBS', 'ACTIVE', NOW(), NOW());
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM regulators
WHERE name IN ('BANK OF UGANDA','INSURANCE REGULATORY AUTHORITY','CAPITAL MARKETS AUTHORITY','UNBS');
-- +goose StatementEnd