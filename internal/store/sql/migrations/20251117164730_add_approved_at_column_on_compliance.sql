-- +goose Up
-- +goose StatementBegin
    ALTER TABLE complaince ADD COLUMN approved_at TIMESTAMP;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE complaince DROP COLUMN approved_at;
-- +goose StatementEnd
