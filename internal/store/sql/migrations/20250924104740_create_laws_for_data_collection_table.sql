-- +goose Up
-- +goose StatementBegin
CREATE TABLE laws_for_data_collection (
                                  id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                                  name VARCHAR(255) NOT NULL UNIQUE,
                                  description VARCHAR(500),
                                  status VARCHAR(8) NOT NULL CHECK (status IN ('ACTIVE', 'INACTIVE')),
                                  created_at TIMESTAMP NOT NULL DEFAULT now(),
                                  updated_at TIMESTAMP NOT NULL DEFAULT now()
);

-- Indexes
CREATE INDEX idx_laws_for_data_collection_status ON laws_for_data_collection(status);
CREATE INDEX idx_laws_for_data_collection_name ON laws_for_data_collection(name);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_laws_for_data_collection_name;
DROP INDEX IF EXISTS idx_laws_for_data_collection_status;
DROP TABLE IF EXISTS laws_for_data_collection;
-- +goose StatementEnd