-- +goose Up
-- +goose StatementBegin
ALTER TABLE complaince ADD COLUMN filename VARCHAR(200);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE complaince DROP COLUMN filename;
-- +goose StatementEnd
