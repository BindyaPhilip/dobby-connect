-- +goose Up
-- +goose StatementBegin
CREATE TABLE professional_qualifications (
                                             id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                                             name VARCHAR(100) NOT NULL UNIQUE,
                                             description TEXT,
                                             status VARCHAR(16) NOT NULL DEFAULT 'ACTIVE',
                                             created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL,
                                             updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL
);

-- Add indexes
CREATE INDEX idx_professional_qualifications_name ON professional_qualifications(name);
CREATE INDEX idx_professional_qualifications_status ON professional_qualifications(status);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS professional_qualifications;
-- +goose StatementEnd