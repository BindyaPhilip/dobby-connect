-- +goose Up
-- +goose StatementBegin
CREATE TABLE investigations
(
    id             UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    application_id UUID NOT NULL REFERENCES applications (id),
    comment TEXT,
    dpp_comment TEXT,
    dpp_report_filename TEXT,
    created_at                       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at                       TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_investigations_application_id UNIQUE (application_id)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE investigations;
-- +goose StatementEnd
