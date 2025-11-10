-- +goose Up
-- +goose StatementBegin
CREATE TYPE registry_status AS ENUM (
    'REGISTERED',
    'PROBATIONARY_REGISTERED',
    'DE_REGISTERED'
    );
CREATE TABLE registry
(
    id                    UUID        DEFAULT gen_random_uuid() NOT NULL
        CONSTRAINT registry_pkey PRIMARY KEY,
    registration_number    varchar(16)                           NOT NULL,
    name                  VARCHAR(255)                          NOT NULL,
    email                 VARCHAR(255)                          NOT NULL,
    phone                 VARCHAR(20)                           NOT NULL,
    classification_id     UUID                                  NOT NULL REFERENCES classifications (id) ON DELETE CASCADE ON UPDATE CASCADE,
    primary_regulator_id  UUID                                  NULL REFERENCES regulators (id) ON DELETE SET NULL ON UPDATE CASCADE,
    is_banking            BOOLEAN                               NOT NULL,
    village_id            UUID                                  NOT NULL REFERENCES admin_units (id) ON DELETE CASCADE ON UPDATE CASCADE,
    street_address        VARCHAR(255)                          NOT NULL,
    category              VARCHAR(50)                           NOT NULL,
    nature_of_business_id UUID                                  NOT NULL REFERENCES nature_of_businesses (id) ON DELETE CASCADE ON UPDATE CASCADE,
    date_of_effect        date                                  NOT NULL,
    application_id        UUID                                  NOT NULL,
    status                registry_status                       NOT NULL DEFAULT 'REGISTERED'::registry_status,
    commencement_date     date                                  NOT NULL,
    created_at            timestamptz DEFAULT now()             NOT NULL,
    updated_at            timestamptz DEFAULT now()             NOT NULL,
    CONSTRAINT uk_registry_application_id UNIQUE (application_id),
    CONSTRAINT uk_registry_rn UNIQUE (registration_number)
);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE registry;
-- +goose StatementEnd