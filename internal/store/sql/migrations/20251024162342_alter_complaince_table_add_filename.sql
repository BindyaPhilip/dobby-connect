-- +goose Up
-- +goose StatementBegin
ALTER TABLE compliance ADD COLUMN filename VARCHAR(200);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE compliance DROP COLUMN filename;
-- +goose StatementEnd
