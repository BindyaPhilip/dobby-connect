-- +goose Up
-- +goose StatementBegin
alter table tour.permits
    add column file_name varchar null;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
alter table tour.permits
    drop column file_name;
-- +goose StatementEnd
