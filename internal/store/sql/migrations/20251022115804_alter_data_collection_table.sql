-- +goose Up
-- +goose StatementBegin
ALTER TABLE data_collections ADD COLUMN position BIGINT NOT NULL default 0;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE data_collections DROP COLUMN position;
-- +goose StatementEnd
