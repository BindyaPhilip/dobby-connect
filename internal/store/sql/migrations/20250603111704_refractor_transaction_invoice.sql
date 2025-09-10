-- +goose Up
-- +goose StatementBegin
alter table tour.bookings_transaction drop column payment_method;
alter table tour.bookings_transaction drop column msisdn;
alter table tour.bookings_invoice add column payment_method varchar not null;
alter table tour.bookings_invoice add column msisdn text null;
alter table tour.bookings_invoice add column prn text null;
alter table tour.bookings_invoice add column external_reference text null;
alter table tour.bookings_invoice add column remarks text null;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
alter table tour.bookings_transaction add column payment_method varchar not null;
alter table tour.bookings_transaction add column msisdn varchar not null;
alter table tour.bookings_invoice drop column payment_method;
alter table tour.bookings_invoice drop column msisdn;
alter table tour.bookings_invoice drop column prn;
alter table tour.bookings_invoice drop column external_reference;
alter table tour.bookings_invoice drop column remarks;
-- +goose StatementEnd
