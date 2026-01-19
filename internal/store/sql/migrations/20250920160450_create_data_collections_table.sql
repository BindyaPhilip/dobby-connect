-- +goose Up
-- +goose StatementBegin
CREATE TABLE data_collections (
                                  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                                  name VARCHAR(255) NOT NULL UNIQUE,
                                  description VARCHAR(500),
                                  position BIGINT NOT NULL default 0,
                                  scope VARCHAR(50) NOT NULL DEFAULT 'PERSONAL',
                                  options JSONB NOT NULL,
                                  status VARCHAR(8) NOT NULL CHECK (status IN ('ACTIVE', 'INACTIVE')),
                                  selection_type VARCHAR(8) NOT NULL CHECK (selection_type IN ('single', 'multiple')),
                                  created_at TIMESTAMP NOT NULL DEFAULT now(),
                                  updated_at TIMESTAMP NOT NULL DEFAULT now()
);

-- Indexes
CREATE INDEX idx_data_collections_status ON data_collections(status);
CREATE INDEX idx_data_collections_selection_type ON data_collections(selection_type);
CREATE INDEX idx_data_collections_scope ON data_collections(scope);
CREATE INDEX idx_data_collections_options ON data_collections USING gin (options jsonb_path_ops);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_data_collections_options;
DROP INDEX IF EXISTS idx_data_collections_selection_type;
DROP INDEX IF EXISTS idx_data_collections_status;
DROP TABLE IF EXISTS data_collections;
-- +goose StatementEnd