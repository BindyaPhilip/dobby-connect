-- +goose Up
-- +goose StatementBegin
ALTER TABLE application_task_queue
    ADD COLUMN is_manual BOOLEAN NOT NULL DEFAULT false;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE application_task_queue
    DROP COLUMN is_manual;
-- +goose StatementEnd
