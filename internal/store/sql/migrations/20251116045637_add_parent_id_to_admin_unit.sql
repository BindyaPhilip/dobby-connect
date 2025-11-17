-- +goose Up
-- +goose StatementBegin
ALTER TABLE admin_units ADD COLUMN parent_id UUID;

-- Add foreign key constraint
ALTER TABLE admin_units
    ADD CONSTRAINT fk_admin_units_parent
        FOREIGN KEY (parent_id) REFERENCES admin_units(id);

-- Add index for better performance on parent queries
CREATE INDEX idx_admin_units_parent_id ON admin_units(parent_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- Remove the index first
DROP INDEX IF EXISTS idx_admin_units_parent_id;

-- Remove the foreign key constraint
ALTER TABLE admin_units DROP CONSTRAINT IF EXISTS fk_admin_units_parent;

-- Finally remove the column
ALTER TABLE admin_units DROP COLUMN IF EXISTS parent_id;
-- +goose StatementEnd