-- +goose Up
-- +goose StatementBegin
CREATE TABLE IF NOT EXISTS deregistration
(
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    application_id UUID                           NOT NULL REFERENCES applications (id)
        ON DELETE CASCADE ON UPDATE CASCADE,

    registry_id    UUID                           NOT NULL REFERENCES registry (id),
    applicant_name VARCHAR(255) NOT NULL,
    applicant_email VARCHAR(255) NOT NULL,
    applicant_phone VARCHAR(50) NOT NULL,
    applicant_title VARCHAR(100) NOT NULL,
    reason TEXT NOT NULL,
    deletion_plan TEXT NOT NULL,
    additional_comments TEXT,
    created_at     TIMESTAMPTZ      DEFAULT NOW() NOT NULL,
    updated_at     TIMESTAMPTZ      DEFAULT NOW() NOT NULL,

    CONSTRAINT uq_deregistration_application_id UNIQUE (application_id)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE deregistration;
-- +goose StatementEnd
