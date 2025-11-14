-- +goose Up
-- +goose StatementBegin
ALTER TABLE complaints
    ADD COLUMN file_name TEXT;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE complaints
DROP COLUMN IF EXISTS file_name;
-- +goose StatementEnd
