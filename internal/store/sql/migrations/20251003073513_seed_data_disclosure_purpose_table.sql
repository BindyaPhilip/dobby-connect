-- +goose Up
-- +goose StatementBegin


INSERT INTO data_disclosure_purpose (name)
VALUES
    ('Legal Compliance'),
    ('Regulatory Reporting'),
    ('Service Delivery'),
    ('Audit Purposes'),
    ('Business Operations'),
    ('Security Purposes'),
    ('Data Processing'),
    ('Payment Processing');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM data_disclosure_purpose
WHERE name IN (
               'Legal Compliance',
               'Regulatory Reporting',
               'Service Delivery',
               'Audit Purposes',
               'Business Operations',
               'Security Purposes',
               'Data Processing',
               'Payment Processing'
    );
-- +goose StatementEnd