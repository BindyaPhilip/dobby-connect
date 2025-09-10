-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS tour.operator_application
(
    id                      uuid UNIQUE PRIMARY KEY DEFAULT gen_random_uuid(),
    name                    varchar           NOT NULL,
    email                   varchar           NOT NULL,
    phone_number            varchar           NOT NULL,
    brn                     varchar           NOT NULL,
    incorporation_date      date              NOT NULL,
    utb_license_number      varchar           NOT NULL,
    status                  varchar           NOT NULL DEFAULT 'PENDING',
    remarks                 varchar           NULL,
    verified_at             timestamp         NULL,
    rejected_at             timestamp         NULL,
    updated_at              timestamp         NOT NULL DEFAULT current_timestamp,
    created_at              timestamp         NOT NULL DEFAULT current_timestamp
);

CREATE TABLE IF NOT EXISTS tour.operator_application_documents
(
    id             uuid UNIQUE PRIMARY KEY DEFAULT gen_random_uuid(),
    application_id uuid      NOT NULL,
    country_id     uuid,
    name           varchar   NOT NULL,
    document_type  varchar   NOT NULL,
    document_no    varchar   NOT NULL,
    verified_at    timestamp,
    deactivated_at timestamp,
    created_at     timestamp NOT NULL      DEFAULT current_timestamp,
    updated_at     timestamp NOT NULL      DEFAULT current_timestamp
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS tour.operator_application;
DROP TABLE IF EXISTS tour.operator_application_documents;
-- +goose StatementEnd
