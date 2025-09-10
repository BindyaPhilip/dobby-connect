-- +goose Up
-- +goose StatementBegin
alter table tour.permits
    add column status varchar not null default 'active';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
alter table tour.permits
drop column status;
-- +goose StatementEnd
