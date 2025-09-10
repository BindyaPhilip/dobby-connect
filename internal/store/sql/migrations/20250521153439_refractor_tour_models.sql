-- +goose Up
-- +goose StatementBegin
alter table tour.bookings_transaction
    alter column remarks drop not null;

alter table tour.bookings_transaction
    alter column msisdn drop not null;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
alter table tour.bookings_transaction
    alter column remarks set not null;

alter table tour.bookings_transaction
    alter column msisdn set not null;
-- +goose StatementEnd
