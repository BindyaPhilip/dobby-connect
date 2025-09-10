-- +goose Up
-- +goose StatementBegin
alter table tour.bookings_transaction 
    add column invoice_item_id uuid not null;
create unique index if not exists unique_reference 
    on tour.bookings_transaction (reference);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
alter table tour.bookings_transaction drop column invoice_item_id ;
alter table tour.bookings_transaction
    DROP CONSTRAINT if exists unique_reference;
-- +goose StatementEnd
