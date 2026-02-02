-- +goose Up
-- +goose StatementBegin
CREATE TABLE registration_data_collections (
                                               id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                                               registration_id UUID NOT NULL REFERENCES registrations(id) ON DELETE CASCADE ON UPDATE CASCADE,
                                               data_collection_id UUID NOT NULL REFERENCES data_collections(id) ON DELETE RESTRICT ON UPDATE CASCADE,
                                               name VARCHAR(255) NOT NULL,
                                               options JSONB NOT NULL,
                                               other_data_category TEXT,
                                               created_at TIMESTAMP NOT NULL DEFAULT now(),
                                               updated_at TIMESTAMP NOT NULL DEFAULT now(),
                                               UNIQUE (registration_id, data_collection_id)
);

-- Indexes
CREATE INDEX idx_rdc_registration_id ON registration_data_collections(registration_id);
CREATE INDEX idx_rdc_data_collection_id ON registration_data_collections(data_collection_id);
CREATE INDEX idx_rdc_name ON registration_data_collections(name);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_rdc_name;
DROP INDEX IF EXISTS idx_rdc_data_collection_id;
DROP INDEX IF EXISTS idx_rdc_registration_id;
DROP TABLE IF EXISTS registration_data_collections;
-- +goose StatementEnd
