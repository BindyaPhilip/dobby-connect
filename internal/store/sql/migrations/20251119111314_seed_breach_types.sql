-- +goose Up
-- +goose StatementBegin
INSERT INTO breach_types(name, description, status, created_at, updated_at)
VALUES
    ('UnAuthorized Access', 'UnAuthorized Access', 'ACTIVE', now(), now()),
    ('Data Loss', 'Data Loss', 'ACTIVE', now(), now()),
    ('System Intrusion', 'System Intrusion', 'ACTIVE', now(), now()),
    ('Malware', 'Malware', 'ACTIVE', now(), now()),
    ('Phishing', 'Phishing', 'ACTIVE', now(), now()),
    ('Insider Threat', 'Insider Threat', 'ACTIVE', now(), now()),
    ('Physical Threat', 'Physical Threat', 'ACTIVE', now(), now()),
    ('Other', 'Other', 'ACTIVE', now(), now());
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
TRUNCATE TABLE breach_types;
-- +goose StatementEnd
