-- +goose Up
-- +goose StatementBegin
ALTER TABLE information_center_resources ADD column is_published BOOLEAN NOT NULL DEFAULT true;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE information_center_resources DROP COLUMN is_published;
-- +goose StatementEnd
