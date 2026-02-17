-- +goose Up
-- +goose StatementBegin
CREATE TABLE individual_basic_details (
                                          id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                                          id_number VARCHAR(100) NOT NULL,
                                          id_type VARCHAR(50) NOT NULL,
                                          first_name VARCHAR(100) NOT NULL,
                                          middle_name VARCHAR(100),
                                          last_name VARCHAR(100) NOT NULL,
                                          registration_id UUID NOT NULL UNIQUE REFERENCES registrations(id)
);

-- Add indexes
CREATE INDEX idx_individual_id_number ON individual_basic_details(id_number);
CREATE INDEX idx_individual_registration_id ON individual_basic_details(registration_id);
CREATE INDEX idx_individual_id_type ON individual_basic_details(id_type);
CREATE INDEX idx_individual_first_name ON individual_basic_details(first_name);
CREATE INDEX idx_individual_last_name ON individual_basic_details(last_name);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS individual_basic_details;
-- +goose StatementEnd