-- +goose Up
-- +goose StatementBegin
CREATE TYPE complaint_type AS ENUM ('INAPPROPRIATE_SECURITY_MEASURES','INACCURATE_PERSONAL_DATA', 'INFRINGEMENT');

CREATE TABLE complaints
(
    id                           UUID PRIMARY KEY DEFAULT gen_random_uuid(),

    application_id               UUID                           NOT NULL REFERENCES applications (id)
        ON DELETE CASCADE ON UPDATE CASCADE,

    complaint_type               complaint_type                 NOT NULL DEFAULT 'INAPPROPRIATE_SECURITY_MEASURES',
    details                      TEXT                           NOT NULL,
    data_collection_id           UUID REFERENCES data_collections (id) ON DELETE RESTRICT ON UPDATE CASCADE,
    options                      JSONB,
    organization_id              UUID REFERENCES registry (id)
        ON DELETE SET NULL ON UPDATE CASCADE,
    organization_name            VARCHAR(255)                   NOT NULL,
    organization_email           VARCHAR(255),
    organization_address         VARCHAR(255),
    organization_phone           VARCHAR(50),
    is_customer                  BOOLEAN                        NOT NULL,
    complained_before            BOOLEAN                        NOT NULL,
    previous_tracking_number     VARCHAR(100),
    previous_communication_model VARCHAR(50),
    previous_contact_first_name  VARCHAR(255),
    previous_contact_last_name   VARCHAR(255),
    previous_contact_email       VARCHAR(255),
    previous_contact_phone       VARCHAR(50),
    file_name                    TEXT,
    decision_filename            TEXT,
    decision            JSONB,
    created_at                   TIMESTAMPTZ      DEFAULT now() NOT NULL,
    updated_at                   TIMESTAMPTZ      DEFAULT now() NOT NULL
);

CREATE TABLE complaint_data_collections
(
    id                 UUID PRIMARY KEY      DEFAULT gen_random_uuid(),

    complaint_id       UUID         NOT NULL REFERENCES complaints (id)
        ON DELETE CASCADE ON UPDATE CASCADE,

    data_collection_id UUID         NOT NULL REFERENCES data_collections (id)
        ON DELETE RESTRICT ON UPDATE CASCADE,

    name               VARCHAR(255) NOT NULL,
    options            JSONB        NOT NULL,

    created_at         TIMESTAMPTZ  NOT NULL DEFAULT now(),
    updated_at         TIMESTAMPTZ  NOT NULL DEFAULT now(),

    UNIQUE (complaint_id, data_collection_id)
);

CREATE INDEX idx_complaints_application_id ON complaints (application_id);
CREATE INDEX idx_complaints_complaint_type_id ON complaints (complaint_type_id);
ALTER TABLE complaints
    ADD CONSTRAINT uq_complaints_application_id UNIQUE (application_id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TYPE complaint_type;
DROP TABLE IF EXISTS complaints;
DROP TABLE IF EXISTS complaint_data_collections;
-- +goose StatementEnd
