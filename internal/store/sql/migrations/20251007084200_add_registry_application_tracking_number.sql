-- +goose Up
-- +goose StatementBegin

-- Add tracking_number column to registry table
ALTER TABLE registry
    ADD COLUMN tracking_number VARCHAR(50);

-- Create indexes for better query performance
CREATE INDEX idx_registry_tracking_number ON registry(tracking_number);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Drop the indexes first
DROP INDEX IF EXISTS idx_registry_tracking_number;

ALTER TABLE registry
    DROP COLUMN tracking_number;

-- +goose StatementEnd