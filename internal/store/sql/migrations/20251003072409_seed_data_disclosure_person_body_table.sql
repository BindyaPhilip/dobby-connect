-- +goose Up
-- +goose StatementBegin
INSERT INTO data_disclosure_person_body (name)
VALUES
    ('Government Agency'),
    ('Law Enforcement'),
    ('Regulatory Body'),
    ('Third Party Service Provider'),
    ('Business Partner'),
    ('Auditor'),
    ('Cloud Service Provider'),
    ('Payment Processor');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM data_disclosure_person_body
WHERE name IN (
               'Government Agency',
               'Law Enforcement',
               'Regulatory Body',
               'Third Party Service Provider',
               'Business Partner',
               'Auditor',
               'Cloud Service Provider',
               'Payment Processor'
    );
-- +goose StatementEnd