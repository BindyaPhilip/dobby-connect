-- +goose Up
-- +goose StatementBegin
CREATE TABLE application_attachments
(
    id             UUID        DEFAULT gen_random_uuid() NOT NULL,
    application_id UUID                                  NOT NULL,
    key            VARCHAR(200)                          NOT NULL,
    section        VARCHAR(200),
    file_name      text                                  NOT NULL,
    mime_type      text                                    NOT NULL,
    created_at     timestamptz DEFAULT now()             NOT NULL,
    updated_at     timestamptz DEFAULT now()             NOT NULL,
    CONSTRAINT application_attachments_pkey PRIMARY KEY (id),
    CONSTRAINT application_attachments_application_id_fkey FOREIGN KEY (application_id) REFERENCES applications (id),

    -- UNIQUE constraint to ensure key is unique per application
    CONSTRAINT unique_key_per_application UNIQUE (application_id, key)
);

-- Indexes for better performance
CREATE INDEX idx_application_attachments_application_id ON application_attachments USING btree (application_id);
CREATE INDEX idx_application_attachments_key ON application_attachments USING btree (key);
INSERT INTO application_attachments (application_id, key, file_name, mime_type, created_at, updated_at)
SELECT
    r.application_id,
    ra.key,
    ra.file_name,
    'application_type',
    ra.created_at,
    ra.updated_at
FROM registration_attachments ra
         JOIN registrations r ON r.id = ra.registration_id;
DROP TABLE registration_attachments CASCADE;
DROP TABLE complaince_attachments CASCADE;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE application_attachments;
-- +goose StatementEnd
