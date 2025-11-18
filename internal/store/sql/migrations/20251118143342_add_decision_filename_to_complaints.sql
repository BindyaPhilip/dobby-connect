-- +goose Up
-- +goose StatementBegin
ALTER TABLE complaints
    ADD COLUMN IF NOT EXISTS decision_filename TEXT;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE complaints
DROP COLUMN IF EXISTS decision_filename;
-- +goose StatementEnd
