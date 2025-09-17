-- +goose Up
-- +goose StatementBegin
CREATE TABLE registrations (
                            id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                            email VARCHAR(255) NOT NULL,
                            phone VARCHAR(50) NOT NULL,
                            classification_id UUID NOT NULL,
                            primary_regulator_id UUID NULL,
                            is_banking BOOLEAN NOT NULL,
                            village_id UUID NOT NULL,
                            street_address VARCHAR(255) NOT NULL,
                            category VARCHAR(100) NOT NULL,
                            nature_of_business_id UUID NOT NULL,
                            updated_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),

                            CONSTRAINT fk_classification FOREIGN KEY (classification_id) REFERENCES classifications(id),
                            CONSTRAINT fk_nature_of_business FOREIGN KEY (nature_of_business_id) REFERENCES nature_of_businesses(id),
                            CONSTRAINT fk_village FOREIGN KEY (village_id) REFERENCES admin_units(id),
                            CONSTRAINT fk_regulator FOREIGN KEY (primary_regulator_id) REFERENCES regulators(id)
);

-- Indexes
CREATE INDEX idx_registration_email ON registrations (email);
CREATE INDEX idx_registration_phone ON registrations (phone);
CREATE INDEX idx_registration_classification_id ON registrations (classification_id);
CREATE INDEX idx_registration_primary_regulator_id ON registrations (primary_regulator_id);
CREATE INDEX idx_registration_is_banking ON registrations (is_banking);
CREATE INDEX idx_registration_village_id ON registrations (village_id);
CREATE INDEX idx_registration_street_address ON registrations (street_address);
CREATE INDEX idx_registration_category ON registrations (category);
CREATE INDEX idx_registration_nature_of_business_id ON registrations (nature_of_business_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS registrations;
-- +goose StatementEnd