-- +goose Up
ALTER TABLE registration_data_collection_purposes
    ADD COLUMN other_law_description TEXT;

-- +goose Down
ALTER TABLE registration_data_collection_purposes
    DROP COLUMN IF EXISTS other_law_description;
