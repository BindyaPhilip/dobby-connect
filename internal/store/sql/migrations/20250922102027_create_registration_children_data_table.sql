-- +goose Up
-- +goose StatementBegin
CREATE TABLE registration_children_data (
                                               id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                                               registration_id UUID NOT NULL REFERENCES registrations(id) ON DELETE CASCADE ON UPDATE CASCADE,
                                               data_collection_id UUID NOT NULL REFERENCES data_collections(id) ON DELETE RESTRICT ON UPDATE CASCADE,
                                               name VARCHAR(255) NOT NULL,
                                               options JSONB NOT NULL,
                                               created_at TIMESTAMP NOT NULL DEFAULT now(),
                                               updated_at TIMESTAMP NOT NULL DEFAULT now(),
                                               UNIQUE (registration_id, data_collection_id)
);

-- Indexes
CREATE INDEX idx_rcd_registration_id ON registration_children_data(registration_id);
CREATE INDEX idx_rcd_data_collection_id ON registration_children_data(data_collection_id);
CREATE INDEX idx_rcd_name ON registration_children_data(name);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_rcd_name;
DROP INDEX IF EXISTS idx_rcd_data_collection_id;
DROP INDEX IF EXISTS idx_rcd_registration_id;
DROP TABLE IF EXISTS registration_children_data;
-- +goose StatementEnd