-- +goose Up
-- +goose StatementBegin
CREATE TABLE admin_units (
                             id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
                             name VARCHAR(255) NOT NULL,
                             type VARCHAR(50) NOT NULL,
                             data JSONB
);

-- Optional: add indexes for faster lookups
CREATE INDEX idx_admin_units_name ON admin_units (name);
CREATE INDEX idx_admin_units_type ON admin_units (type);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP TABLE IF EXISTS admin_units;
-- +goose StatementEnd