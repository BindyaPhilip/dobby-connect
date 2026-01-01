-- +goose Up
-- +goose StatementBegin
CREATE TYPE application_type AS ENUM ('REGISTRATION','RENEWAL','CHANGE_OF_PARTICULARS','DEREGISTRATION',
    'COMPLIANCE','REMEDIAL_ACTION_PLAN','COMPLAINT','BREACH','DOCUMENT_CERTIFICATION',
    'DATA_PROTECTION_AND_IMPACT_ASSESSMENT',
    'ADEQUACY_ASSESSMENT','AUDITS','INSPECTIONS');

CREATE TABLE IF NOT EXISTS applications
(
    id              UUID PRIMARY KEY         DEFAULT gen_random_uuid(),
    tracking_number VARCHAR(16) UNIQUE                     NOT NULL,
    type            application_type                       NOT NULL,
    status          VARCHAR(16)                            NOT NULL,
    created_at      TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL,
    updated_at      TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL
);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX idx_applications_type ON applications (type);
-- +goose StatementEnd

-- +goose StatementBegin
CREATE INDEX idx_applications_status ON applications (status);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS applications;
-- +goose StatementEnd