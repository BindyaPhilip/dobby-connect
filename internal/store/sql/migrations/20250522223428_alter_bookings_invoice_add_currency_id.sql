-- +goose Up
-- +goose StatementBegin
alter table tour.bookings_invoice
    add column currency_id uuid null;

alter table tour.bookings_invoice_item
    add column currency_id uuid null;

alter table tour.bookings_transaction
    add column currency_id uuid null;

alter table tour.bookings_invoice
drop column currency;

alter table tour.bookings_invoice_item
drop column currency;

alter table tour.bookings_transaction
drop column currency;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
alter table tour.bookings_invoice
drop column currency_id;

alter table tour.bookings_invoice_item
drop column currency_id;

alter table tour.bookings_transaction
drop column currency_id;

alter table tour.bookings_invoice
    add column currency varchar not null;

alter table tour.bookings_invoice_item
    add column currency varchar not null;

alter table tour.bookings_transaction
    add column currency varchar not null;
-- +goose StatementEnd
