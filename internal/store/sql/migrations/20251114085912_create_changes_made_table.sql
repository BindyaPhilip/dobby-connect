-- +goose Up
-- +goose StatementBegin
CREATE TABLE changes_made(
                             id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                             registry_id UUID NOT NULL references registry(id) ON DELETE CASCADE,
                             application_id UUID NOT NULL references registry(id) ON DELETE CASCADE,
                             changes jsonb NOT NULL,
                             created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL,
                             updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL
);

-- Add indexes for better query performance
CREATE INDEX idx_changes_made_registry_id ON changes_made(registry_id);
CREATE INDEX idx_changes_made_created_at ON changes_made(created_at);

-- +goose StatementEnd