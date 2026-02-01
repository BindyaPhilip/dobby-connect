-- +goose Up
-- +goose StatementBegin

CREATE TYPE registration_type AS ENUM (
    'ENTITY',
    'INDIVIDUAL'
    );

CREATE TABLE registrations
(
    id                       UUID PRIMARY KEY         DEFAULT gen_random_uuid(),
    application_id UUID NOT NULL unique references applications(id),
    type registration_type NOT NULL default 'ENTITY'::registration_type,
    email                    VARCHAR(255)                           NOT NULL,
    phone                    VARCHAR(20)                            NOT NULL,
    data_sources             jsonb,
    other_description        VARCHAR(200),
    classification_id        UUID REFERENCES classifications (id) ON DELETE CASCADE ON UPDATE CASCADE,
    primary_regulator_id     UUID REFERENCES regulators (id),
    secondary_regulator_id   UUID REFERENCES regulators (id),
    is_banking               BOOLEAN                                NOT NULL,
    country_id               UUID references admin_units (id) ON DELETE CASCADE,
    address                  TEXT,
    village_id               UUID REFERENCES admin_units (id) ON DELETE CASCADE ON UPDATE CASCADE,
    street_address           VARCHAR(255)                           NOT NULL,
    category                 jsonb not null,
    nature_of_business_id    UUID REFERENCES nature_of_businesses (id) ON DELETE CASCADE ON UPDATE CASCADE,
    other_nature_of_business TEXT,
    nationality_id UUID references admin_units(id) ON DELETE SET NULL,
    updated_at               TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL,
    created_at               TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL
);

-- Optimized indexes
CREATE INDEX idx_registration_phone ON registrations (phone);
CREATE INDEX idx_registration_classification_id ON registrations (classification_id);
CREATE INDEX idx_registration_primary_regulator_id ON registrations (primary_regulator_id);
CREATE INDEX idx_registration_is_banking ON registrations (is_banking);
CREATE INDEX idx_registration_village_id ON registrations (village_id);
CREATE INDEX idx_registration_street_address ON registrations (street_address);
CREATE INDEX idx_registration_category ON registrations (category);
CREATE INDEX idx_registration_nature_of_business_id ON registrations (nature_of_business_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS registrations;
-- +goose StatementEnd