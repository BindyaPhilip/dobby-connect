-- +goose Up
-- +goose StatementBegin
CREATE TABLE breaches (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    application_id UUID NOT NULL REFERENCES applications (id)
        ON DELETE CASCADE ON UPDATE CASCADE,
    data_sources jsonb,
    other_description VARCHAR(200),
    registry_id UUID NOT NULL REFERENCES registry (id),
    created_at TIMESTAMPTZ DEFAULT NOW() NOT NULL,
    updated_at TIMESTAMPTZ DEFAULT NOW() NOT NULL,

    CONSTRAINT uq_breaches_application_id UNIQUE (application_id)
);


CREATE INDEX idx_breaches_registry_id ON breaches (registry_id);
CREATE INDEX idx_breaches_application_id ON breaches (application_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS breaches;
-- +goose StatementEnd
