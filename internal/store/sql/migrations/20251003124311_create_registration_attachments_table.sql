-- +goose Up
-- +goose StatementBegin
CREATE TABLE registration_attachments
(
    id              UUID        DEFAULT gen_random_uuid() NOT NULL,
    registration_id UUID                                  NOT NULL,
    key             VARCHAR(200)                          NOT NULL,
    file_name       text                                  NOT NULL,
    created_at      timestamptz DEFAULT now()             NOT NULL,
    updated_at      timestamptz DEFAULT now()             NOT NULL,
    CONSTRAINT registration_attachments_pkey PRIMARY KEY (id),
    CONSTRAINT registration_attachments_registration_id_fkey FOREIGN KEY (registration_id) REFERENCES registrations (id),

    -- UNIQUE constraint to ensure key is unique per registration
    CONSTRAINT unique_key_per_registration UNIQUE (registration_id, key)
);

-- Indexes for better performance
CREATE INDEX idx_registration_attachments_registration_id ON registration_attachments USING btree (registration_id);
CREATE INDEX idx_registration_attachments_key ON registration_attachments USING btree (key);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS registration_attachments;
-- +goose StatementEnd