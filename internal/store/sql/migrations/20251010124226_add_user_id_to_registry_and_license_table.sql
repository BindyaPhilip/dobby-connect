-- +goose Up
-- +goose StatementBegin
ALTER TABLE registry ADD column user_id UUID NULL;
ALTER TABLE licenses ADD column user_id UUID NULL;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE registry DROP COLUMN user_id;
ALTER TABLE licenses DROP COLUMN user_id;
-- +goose StatementEnd
