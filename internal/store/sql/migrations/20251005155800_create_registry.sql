-- +goose Up
-- +goose StatementBegin
CREATE TYPE registry_status AS ENUM (
    'REGISTERED',
    'PROBATIONARY_REGISTERED',
    'DE_REGISTERED'
    );



CREATE SEQUENCE IF NOT EXISTS registry_tracking_seq;

-- 2. Store the last reset month
CREATE TABLE IF NOT EXISTS registry_tracking_meta (
                                                      id INT PRIMARY KEY DEFAULT 1,
                                                      last_reset_month TEXT NOT NULL
);

-- Initialize metadata with current month if not exists
INSERT INTO registry_tracking_meta (id, last_reset_month)
VALUES (1, TO_CHAR(NOW(), 'YYMM'))
ON CONFLICT (id) DO NOTHING;

-- 3. Function to auto-reset monthly and generate tracking numbers
CREATE OR REPLACE FUNCTION generate_registry_number()
    RETURNS TEXT AS $$
DECLARE
    seq_num INT;
    year_month TEXT;
    last_month TEXT;
BEGIN
    year_month := TO_CHAR(NOW(), 'YYMM');

    -- Get the last reset month
    SELECT last_reset_month INTO last_month
    FROM registry_tracking_meta
    WHERE id = 1;

    -- Reset sequence if a new month has started
    IF last_month IS DISTINCT FROM year_month THEN
        PERFORM setval('registry_tracking_seq', 1, false);
        UPDATE registry_tracking_meta
        SET last_reset_month = year_month
        WHERE id = 1;
    END IF;

    -- Increment sequence
    seq_num := nextval('registry_tracking_seq');

    -- Return in format PREFIXYYMM-001
    RETURN 'PDPO-' || year_month || '-' || LPAD(seq_num::TEXT, 3, '0');
END;
$$ LANGUAGE plpgsql;

CREATE TABLE registry
(
    id                     UUID        DEFAULT gen_random_uuid() NOT NULL
        CONSTRAINT registry_pkey PRIMARY KEY,
    type registration_type NOT NULL default 'ENTITY'::registration_type,
    user_id                UUID                                  NOT NULL,
    id_number    varchar(50),
    registration_number    varchar(50) NOT NULL DEFAULT generate_registry_number(),
    name                   VARCHAR(255)                          NOT NULL,
    email                  VARCHAR(255)                          NOT NULL,
    phone                  VARCHAR(20)                           NOT NULL,
    classification_id      UUID                                  NOT NULL REFERENCES classifications (id) ON DELETE CASCADE ON UPDATE CASCADE,
    primary_regulator_id   UUID                                  NOT NULL REFERENCES regulators (id),
    secondary_regulator_id UUID REFERENCES regulators (id),
    is_banking             BOOLEAN                               NOT NULL,
    village_id             UUID                                  NOT NULL REFERENCES admin_units (id) ON DELETE CASCADE ON UPDATE CASCADE,
    street_address         VARCHAR(255)                          NOT NULL,
    category               JSONB                           NOT NULL,
    nature_of_business_id  UUID                                  NOT NULL REFERENCES nature_of_businesses (id) ON DELETE CASCADE ON UPDATE CASCADE,
    date_of_effect         date                                  NOT NULL,
    nationality_id UUID references admin_units(id) ON DELETE SET NULL,
    application_id         UUID                                  NOT NULL,
    status                 registry_status                       NOT NULL DEFAULT 'REGISTERED'::registry_status,
    commencement_date      date                                  NOT NULL,
    created_at             timestamptz DEFAULT now()             NOT NULL,
    updated_at             timestamptz DEFAULT now()             NOT NULL,
    CONSTRAINT uk_registry_application_id UNIQUE (application_id),
    CONSTRAINT uk_registry_rn UNIQUE (registration_number)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP FUNCTION IF EXISTS generate_registry_number;
DROP TABLE IF EXISTS registry_tracking_meta;
DROP SEQUENCE IF EXISTS registry_tracking_seq;
DROP TABLE registry;
-- +goose StatementEnd