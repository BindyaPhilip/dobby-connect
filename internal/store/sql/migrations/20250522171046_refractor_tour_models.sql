-- +goose Up
-- +goose StatementBegin
alter table tour.booking_tourists
    add column status varchar not null default 'PENDING';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
alter table tour.booking_tourists
drop column status;
-- +goose StatementEnd
