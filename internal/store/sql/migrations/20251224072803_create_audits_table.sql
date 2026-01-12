-- -- +goose Up
-- -- +goose StatementBegin
CREATE TABLE audits
(
    id             UUID PRIMARY KEY     DEFAULT gen_random_uuid(),
    application_id UUID        NOT NULL
        REFERENCES applications (id) ON DELETE CASCADE ON UPDATE CASCADE,

    created_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at     TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT uq_audit_app_id UNIQUE (application_id)
);

-- -- +goose StatementEnd
--
-- -- +goose Down
-- -- +goose StatementBegin
-- SELECT 'down SQL query';
-- -- +goose StatementEnd
