-- +goose Up
-- +goose StatementBegin
CREATE TABLE dpo_details
(
    id                  UUID PRIMARY KEY         DEFAULT gen_random_uuid(),
    email               VARCHAR(100)                           NOT NULL,
    phone               VARCHAR(20)                            NOT NULL,
    type                VARCHAR(50)                            NOT NULL,
    first_name          VARCHAR(50)                            NOT NULL,
    last_name           VARCHAR(50)                            NOT NULL,
    years_of_experience VARCHAR(20) NOT NULL DEFAULT '1-2',
    other_titles        JSONB,
    registration_id     UUID                                   NOT NULL UNIQUE REFERENCES registrations (id) ON DELETE CASCADE ON UPDATE CASCADE,
    country_id          UUID                                   NOT NULL REFERENCES admin_units (id) ON DELETE RESTRICT ON UPDATE CASCADE,
    village_id          UUID                                   REFERENCES admin_units (id) ON DELETE RESTRICT ON UPDATE CASCADE,
    address             TEXT,
    title_id            UUID                                   NOT NULL REFERENCES pdpo_dpo_titles (id) ON DELETE RESTRICT ON UPDATE CASCADE,
    created_at          TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL,
    updated_at          TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL
);

-- Add optimized indexes
-- Index on frequently searched / filtered columns
CREATE UNIQUE INDEX idx_dpo_registration_id ON dpo_details (registration_id);
CREATE INDEX idx_dpo_email ON dpo_details (email);
CREATE INDEX idx_dpo_phone ON dpo_details (phone);
CREATE INDEX idx_dpo_name ON dpo_details (first_name, last_name);
CREATE INDEX idx_dpo_village_id ON dpo_details (village_id);
CREATE INDEX idx_dpo_title_id ON dpo_details (title_id);
CREATE INDEX idx_dpo_type ON dpo_details (type);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS dpo_details;
-- +goose StatementEnd