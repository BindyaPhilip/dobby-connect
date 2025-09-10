-- +goose Up
-- +goose StatementBegin
alter table tour.bookings_transaction add column booking_id uuid not null;
alter table tour.bookings_transaction add column booking_tourist_id uuid not null;
alter table tour.bookings_transaction drop column invoice_item_id;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
alter table tour.bookings_transaction drop column booking_id;
alter table tour.bookings_transaction drop column booking_tourist_id;
alter table tour.bookings_transaction add column invoice_item_id uuid not null;
-- +goose StatementEnd
