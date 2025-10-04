-- +goose Up
-- +goose StatementBegin
CREATE TABLE pdpo_dpo_titles (
                                 id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                                 name VARCHAR(100) NOT NULL UNIQUE,
                                 description TEXT,
                                 status VARCHAR(16) NOT NULL DEFAULT 'ACTIVE',
                                 created_at TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL,
                                 updated_at TIMESTAMP WITH TIME ZONE DEFAULT NOW() NOT NULL
);

-- Add indexes
CREATE INDEX idx_pdpo_dpo_titles_name ON pdpo_dpo_titles(name);
CREATE INDEX idx_pdpo_dpo_titles_status ON pdpo_dpo_titles(status);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS pdpo_dpo_titles;
-- +goose StatementEnd