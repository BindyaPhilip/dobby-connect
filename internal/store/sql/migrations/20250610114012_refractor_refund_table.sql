-- +goose Up
-- +goose StatementBegin
ALTER TABLE tour.bookings_refund
    ADD CONSTRAINT unique_refund_reference UNIQUE (reference);

alter table tour.bookings_refund add column level int not null default 1;

ALTER TABLE tour.bookings_refund ADD CONSTRAINT fk_refund_booking FOREIGN KEY (booking_id) REFERENCES tour.bookings (id);

ALTER TABLE tour.bookings_refund ADD CONSTRAINT fk_refund_booking_tourist FOREIGN KEY (tourist_id) REFERENCES tour.booking_tourists (id);

ALTER TABLE tour.bookings_refund ADD CONSTRAINT fk_refund_invoice FOREIGN KEY (invoice_id) REFERENCES tour.bookings_invoice (id);

ALTER TABLE tour.bookings_refund ADD CONSTRAINT fk_refund_transaction FOREIGN KEY (transaction_id) REFERENCES tour.bookings_transaction (id);

ALTER TABLE tour.bookings_refund ADD CONSTRAINT fk_refund_currency FOREIGN KEY (currency_id) REFERENCES finance.currencies (id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE tour.bookings_refund
DROP CONSTRAINT unique_refund_reference;

alter table tour.bookings_refund drop column level;

ALTER TABLE tour.bookings_refund
DROP CONSTRAINT fk_refund_booking;

ALTER TABLE tour.bookings_refund
DROP CONSTRAINT fk_refund_booking_tourist;

ALTER TABLE tour.bookings_refund
DROP CONSTRAINT fk_refund_invoice;

ALTER TABLE tour.bookings_refund
DROP CONSTRAINT fk_refund_transaction;

ALTER TABLE tour.bookings_refund
DROP CONSTRAINT fk_refund_currency;
-- +goose StatementEnd
