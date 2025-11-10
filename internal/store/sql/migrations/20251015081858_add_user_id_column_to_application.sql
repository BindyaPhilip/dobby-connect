-- +goose Up
-- +goose StatementBegin
ALTER TABLE applications ADD COLUMN user_id uuid;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE applications DROP column user_id;
-- +goose StatementEnd
