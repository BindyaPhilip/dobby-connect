-- +goose Up
-- +goose StatementBegin
alter table tour.bookings
    add column currency_id uuid null;

alter table tour.booking_tourists
    add column currency_id uuid null;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
alter table tour.bookings
drop column currency_id;

alter table tour.booking_tourists
drop column currency_id;
-- +goose StatementEnd
