-- +goose Up
-- +goose StatementBegin
ALTER TABLE complaince_policy_details ADD COLUMN attachments jsonb NOT NULL DEFAULT '{}';
ALTER TABLE complaince_policy_details DROP COLUMN filename;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE complaince_policy_details ADD COLUMN filename text;
ALTER TABLE complaince_policy_details DROP COLUMN attachments;
-- +goose StatementEnd