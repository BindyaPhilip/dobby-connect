-- +goose Up
-- +goose StatementBegin
ALTER TABLE payments ADD COLUMN IF NOT EXISTS tracking_number VARCHAR(100) NOT NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE payments DROP COLUMN tracking_number;
-- +goose StatementEnd
