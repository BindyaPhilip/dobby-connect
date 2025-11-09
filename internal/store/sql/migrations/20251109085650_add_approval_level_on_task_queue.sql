-- +goose Up
-- +goose StatementBegin
ALTER TABLE application_task_queue ADD COLUMN approval_level BIGINT NOT NULL default 1;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE application_task_queue DROP COLUMN approval_level;
-- +goose StatementEnd
