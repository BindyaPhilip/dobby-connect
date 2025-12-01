-- +goose Up
-- +goose StatementBegin
ALTER TABLE applications ADD COLUMN query_responded_at TIMESTAMP WITH TIME ZONE;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE applications DROP COLUMN query_responded_at;
-- +goose StatementEnd
