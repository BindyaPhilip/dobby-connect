-- +goose Up
CREATE TABLE registration_data_collection_purposes (
                                          id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                                          registration_id UUID NOT NULL UNIQUE,
                                          purpose VARCHAR(255) NOT NULL,
                                          law_for_data_collection_id UUID NOT NULL,
                                          total_records BIGINT NOT NULL,
                                          percentage_annual_growth REAL NOT NULL,
                                          retention_period BIGINT NOT NULL,
                                          created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                                          updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,

                                          CONSTRAINT fk_registration FOREIGN KEY (registration_id) REFERENCES registrations(id) on UPDATE cascade on delete cascade ,
                                          CONSTRAINT fk_law FOREIGN KEY (law_for_data_collection_id) REFERENCES laws_for_data_collection(id) on UPDATE cascade on delete restrict
);

CREATE INDEX idx_registration_data_collection_purposes_law_id ON registration_data_collection_purposes(law_for_data_collection_id);

-- +goose Down
DROP TABLE IF EXISTS registration_data_collection_purposes;