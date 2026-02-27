-- +goose Up
-- +goose StatementBegin
ALTER TABLE breaches ADD COLUMN report JSONB;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE breaches DROP COLUMN IF EXISTS report;
-- +goose StatementEnd