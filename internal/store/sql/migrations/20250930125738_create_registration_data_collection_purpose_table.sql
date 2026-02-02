-- +goose Up
-- +goose StatementBegin
CREATE TABLE registration_data_collection_purposes (
                                          id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                                          registration_id UUID NOT NULL UNIQUE,
                                          purpose VARCHAR(255) NOT NULL,
                                          retention_period VARCHAR(20) NOT NULL,
                                          created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                                          updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                                          CONSTRAINT fk_registration FOREIGN KEY (registration_id) REFERENCES registrations(id) on UPDATE cascade on delete cascade
);

CREATE TABLE registration_data_collection_laws (
                                                       id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                                                       registration_id UUID NOT NULl NOT NULL references registrations(id),
                                                       law_id UUID NOT NULL REFERENCES laws_for_data_collection(id),
                                                       created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                                                       updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                                                           CONSTRAINT uk_registration_law
                                                               UNIQUE (registration_id, law_id)
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS registration_data_collection_purposes;
DROP TABLE IF EXISTS registration_data_collection_laws;
-- +goose StatementEnd