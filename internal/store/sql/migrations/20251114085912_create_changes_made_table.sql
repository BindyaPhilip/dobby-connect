-- +goose Up
-- +goose StatementBegin
CREATE TABLE changes_made
(
    id             UUID PRIMARY KEY         DEFAULT gen_random_uuid(),
    registry_id    UUID                                   NOT NULL references registry (id) ON DELETE CASCADE,
    application_id UUID                                   NOT NULL references applications (id) ON DELETE CASCADE,
    section        VARCHAR(200)                           NOT NULL,
    field_name     VARCHAR(200)                           NOT NULL,
    changes        jsonb                                  NOT NULL,
    created_at     TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL,
    updated_at     TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL,
    CONSTRAINT changes_made_unique_app_section_field
        UNIQUE (application_id, section, field_name)
);

-- Add indexes for better query performance
CREATE INDEX idx_changes_made_registry_id ON changes_made (registry_id);
CREATE INDEX idx_changes_made_application_id ON changes_made (application_id);
CREATE INDEX idx_changes_made_created_at ON changes_made (created_at);

-- +goose StatementEnd