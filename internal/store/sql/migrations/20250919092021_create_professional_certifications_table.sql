-- +goose Up
-- +goose StatementBegin
CREATE TABLE professional_certifications (
                                             id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                                             name VARCHAR(255) NOT NULL UNIQUE,
                                             description TEXT,
                                             position BIGINT NOT NULL DEFAULT 0,
                                             status VARCHAR(50) NOT NULL DEFAULT 'ACTIVE',
                                             created_at TIMESTAMP WITH TIME ZONE DEFAULT now(),
                                             updated_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

-- Add indexes
CREATE INDEX idx_professional_certifications_name ON professional_certifications(name);
CREATE INDEX idx_professional_certifications_description ON professional_certifications(description);
CREATE INDEX idx_professional_certifications_status ON professional_certifications(status);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS professional_certifications;
-- +goose StatementEnd