-- +goose Up
-- +goose StatementBegin
ALTER TABLE complaince_attachments ADD column section VARCHAR(200);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE complaince_attachments DROP column section;
-- +goose StatementEnd
