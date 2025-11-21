-- +goose Up
-- +goose StatementBegin
CREATE TABLE breaches (
    id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    application_id UUID NOT NULL REFERENCES applications (id)
        ON DELETE CASCADE ON UPDATE CASCADE,

    registry_id UUID NULL REFERENCES registry (id)
        ON DELETE SET NULL ON UPDATE CASCADE,


    first_name VARCHAR(100) NOT NULL,
    last_name VARCHAR(100) NOT NULL,
    email_address VARCHAR(255) NOT NULL,
    phone_number VARCHAR(20) NOT NULL,

    organization_name VARCHAR(255) NOT NULL,
    organization_email VARCHAR(255) NOT NULL,
    organization_address VARCHAR(255) NOT NULL,
    organization_phone VARCHAR(50),

    village_id UUID NOT NULL,

    created_at TIMESTAMPTZ DEFAULT NOW() NOT NULL,
    updated_at TIMESTAMPTZ DEFAULT NOW() NOT NULL,

    CONSTRAINT uq_breaches_application_id UNIQUE (application_id)
);


CREATE INDEX idx_breaches_registry_id ON breaches (registry_id);
CREATE INDEX idx_breaches_application_id ON breaches (application_id);
CREATE INDEX idx_breaches_village_id ON breaches (village_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS breaches;
-- +goose StatementEnd
