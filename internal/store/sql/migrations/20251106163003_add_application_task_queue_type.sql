-- +goose Up
-- +goose StatementBegin
ALTER TYPE application_task_queue_type
    ADD VALUE IF NOT EXISTS 'COMPLIANCE';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
-- irreversible: leave as no-op
SELECT 'no-op';
-- +goose StatementEnd