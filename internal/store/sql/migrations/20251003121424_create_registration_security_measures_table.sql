-- +goose Up
-- +goose StatementBegin
CREATE TABLE registration_security_measures (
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
CREATE INDEX idx_rsm_registration_id ON registration_security_measures(registration_id);
CREATE INDEX idx_rsm_data_collection_id ON registration_security_measures(data_collection_id);
CREATE INDEX idx_rsm_name ON registration_security_measures(name);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_rsm_name;
DROP INDEX IF EXISTS idx_rsm_data_collection_id;
DROP INDEX IF EXISTS idx_rsm_registration_id;
DROP TABLE IF EXISTS registration_security_measures;
-- +goose StatementEnd