-- +goose Up
-- +goose StatementBegin
alter table tour.bookings_transaction add column prn text null;
alter table tour.bookings_transaction add column external_reference text null;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
alter table tour.bookings_transaction drop column prn;
alter table tour.bookings_transaction drop column external_reference;
-- +goose StatementEnd
