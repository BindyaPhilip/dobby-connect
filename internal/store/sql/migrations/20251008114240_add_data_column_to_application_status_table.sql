-- +goose Up
-- +goose StatementBegin
ALTER TABLE application_statuses ADD column data JSONB NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE application_statuses DROP COLUMN data;
-- +goose StatementEnd
