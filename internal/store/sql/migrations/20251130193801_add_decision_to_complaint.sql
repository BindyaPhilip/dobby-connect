-- +goose Up
-- +goose StatementBegin
ALTER TABLE complaints ADD COLUMN decision jsonb;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE complaints DROP COLUMN  decision;
-- +goose StatementEnd
