-- +goose Up
-- +goose StatementBegin
CREATE TABLE professional_memberships (
                                          id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                                          name VARCHAR(255) NOT NULL UNIQUE,
                                          description TEXT,
                                          status VARCHAR(50) NOT NULL DEFAULT 'ACTIVE',
                                          created_at TIMESTAMP WITH TIME ZONE DEFAULT now(),
                                          updated_at TIMESTAMP WITH TIME ZONE DEFAULT now()
);

-- Add indexes
CREATE INDEX idx_professional_memberships_name ON professional_memberships(name);
CREATE INDEX idx_professional_memberships_description ON professional_memberships(description);
CREATE INDEX idx_professional_memberships_status ON professional_memberships(status);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS professional_memberships;
-- +goose StatementEnd
