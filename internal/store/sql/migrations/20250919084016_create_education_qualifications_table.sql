-- +goose Up
-- +goose StatementBegin
CREATE TABLE education_qualifications (
                                             id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                                             name VARCHAR(100) NOT NULL UNIQUE,
                                             description TEXT,
                                             status VARCHAR(16) NOT NULL DEFAULT 'ACTIVE',
                                             created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL,
                                             updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL
);
INSERT INTO education_qualifications (id, name, description, status)
VALUES
    (gen_random_uuid(), 'Primary', 'Primary', 'ACTIVE'),
    (gen_random_uuid(), 'Secondary', 'Secondary', 'ACTIVE'),
    (gen_random_uuid(), 'Tertiary', 'Tertiary', 'ACTIVE'),
    (gen_random_uuid(), 'Undergraduate', 'Undergraduate', 'ACTIVE'),
    (gen_random_uuid(), 'Master’s Degree', 'Master’s Degree', 'ACTIVE'),
    (gen_random_uuid(), 'Doctor of Philosophy (PhD)', 'Doctor of Philosophy (PhD)', 'ACTIVE');


-- Add indexes
CREATE INDEX idx_education_qualifications_name ON education_qualifications(name);
CREATE INDEX idx_education_qualifications_status ON education_qualifications(status);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS education_qualifications;
-- +goose StatementEnd