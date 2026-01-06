-- +goose Up
-- +goose StatementBegin
CREATE TYPE certification_type AS ENUM (
    'EXTRACT_FROM_REGISTRY','CERTIFICATE_OF_REGISTRATION'
    );


CREATE TABLE IF NOT EXISTS certification
(
    id                 UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    application_id     UUID                           NOT NULL REFERENCES applications (id)
        ON DELETE CASCADE ON UPDATE CASCADE,

    registry_id        UUID                           NOT NULL REFERENCES registry (id),
    certification_type certification_type             NOT NULL,
    purpose TEXT NOT NULL,
    sections jsonb,
    applicant_name     VARCHAR(255)                   NOT NULL,
    applicant_email    VARCHAR(255)                   NOT NULL,
    applicant_phone    VARCHAR(50)                    NOT NULL,
    applicant_place    TEXT                    NOT NULL,
    file_name VARCHAR(200),
    created_at         TIMESTAMPTZ      DEFAULT NOW() NOT NULL,
    updated_at         TIMESTAMPTZ      DEFAULT NOW() NOT NULL,

    CONSTRAINT uq_certification_application_id UNIQUE (application_id)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE certification;
-- +goose StatementEnd
