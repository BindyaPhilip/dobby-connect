-- +goose Up
-- +goose StatementBegin
INSERT INTO complaint_types (code, label, is_editable) VALUES
    ('UNAUTHORIZED_COLLECTION_OF_PERSONAL_DATA', 'Unauthorized Collection of Personal Data', TRUE),
    ('DATA_BREACH_SECURITY_INCIDENT', 'Data Breach/Security Incident', TRUE),
    ('UNAUTHORIZED_USE_OF_PERSONAL_DATA', 'Unauthorized Use of Personal Data', TRUE),
    ('INADEQUATE_SECURITY_MEASURES', 'Inadequate Security Measures', TRUE),
    ('RETENTION_PERIOD_VIOLATION', 'Retention Period Violation', TRUE),
    ('DENIAL_OF_ACCESS_TO_PERSONAL_DATA', 'Denial of Access to Personal Data', TRUE),
    ('DENIAL_OF_CORRECTION_REQUEST', 'Denial of Correction Request', TRUE),
    ('DENIAL_OF_DELETION_REQUEST', 'Denial of Deletion Request', TRUE),
    ('OTHER', 'Other', FALSE)
    ON CONFLICT (code) DO NOTHING;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DELETE FROM complaint_types
WHERE code IN (
               'UNAUTHORIZED_COLLECTION_OF_PERSONAL_DATA',
               'DATA_BREACH_SECURITY_INCIDENT',
               'UNAUTHORIZED_USE_OF_PERSONAL_DATA',
               'INADEQUATE_SECURITY_MEASURES',
               'RETENTION_PERIOD_VIOLATION',
               'DENIAL_OF_ACCESS_TO_PERSONAL_DATA',
               'DENIAL_OF_CORRECTION_REQUEST',
               'DENIAL_OF_DELETION_REQUEST',
               'OTHER'
    );
-- +goose StatementEnd
