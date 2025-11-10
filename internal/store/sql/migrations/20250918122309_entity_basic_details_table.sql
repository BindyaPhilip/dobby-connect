-- +goose Up
-- +goose StatementBegin
CREATE TABLE entity_basic_details (
                                      id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                                      registration_number VARCHAR(255) NOT NULL UNIQUE,
                                      entity_type VARCHAR(100) NOT NULL,
                                      organisation_name VARCHAR(255) NOT NULL,
                                      registration_id UUID NOT NULL REFERENCES registrations(id) ON DELETE CASCADE
);
CREATE INDEX idx_entity_basic_details_entity_type ON entity_basic_details (entity_type);
CREATE INDEX idx_entity_basic_details_organisation_name ON entity_basic_details (organisation_name);
CREATE INDEX idx_entity_basic_details_registration_id ON entity_basic_details (registration_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS entity_basic_details;
-- +goose StatementEnd