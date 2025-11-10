-- +goose Up
-- +goose StatementBegin

-- Add license_number column to licenses table
ALTER TABLE licenses
    ADD COLUMN license_number VARCHAR(50);

-- Add filename column to licenses table
ALTER TABLE licenses
    ADD COLUMN filename VARCHAR(255);

-- Create indexes for better query performance
CREATE INDEX idx_licenses_license_number ON licenses(license_number);
CREATE INDEX idx_licenses_filename ON licenses(filename);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin

-- Drop the indexes first
DROP INDEX IF EXISTS idx_licenses_filename;
DROP INDEX IF EXISTS idx_licenses_license_number;

-- Remove the columns
ALTER TABLE licenses
    DROP COLUMN filename;

ALTER TABLE licenses
    DROP COLUMN license_number;

-- +goose StatementEnd