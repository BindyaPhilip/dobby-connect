-- +goose Up
-- +goose StatementBegin
CREATE TABLE user_signatures (
                                 id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                                 user_id UUID NOT NULL,
                                 file_name VARCHAR(255) NOT NULL UNIQUE,
                                 status VARCHAR(50) NOT NULL DEFAULT 'ACTIVE',
                                 created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
                                 updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
);

-- Optimized indexes
CREATE INDEX idx_user_signatures_user_id ON user_signatures(user_id);
CREATE INDEX idx_user_signatures_status ON user_signatures(status);
CREATE INDEX idx_user_signatures_file_name ON user_signatures(file_name);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS user_signatures;
-- +goose StatementEnd