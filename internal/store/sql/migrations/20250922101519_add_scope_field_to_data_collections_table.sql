-- +goose Up
-- +goose StatementBegin
ALTER TABLE data_collections
    ADD COLUMN scope VARCHAR(50) NOT NULL DEFAULT 'PERSONAL';

-- Add index for faster filtering/searching by scope
CREATE INDEX idx_data_collections_scope ON data_collections(scope);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE data_collections
    DROP COLUMN IF EXISTS scope;
-- +goose StatementEnd