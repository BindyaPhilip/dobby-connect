-- +goose Up
-- +goose StatementBegin
ALTER TABLE application_statuses ADD COLUMN level BIGINT NOT NULL default 1;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE application_statuses DROP COLUMN level;
-- +goose StatementEnd
