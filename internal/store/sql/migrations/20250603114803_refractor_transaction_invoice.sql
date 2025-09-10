-- +goose Up
-- +goose StatementBegin
ALTER TABLE tour.bookings_invoice
    ADD CONSTRAINT unique_invoice_no UNIQUE (invoice_no);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE tour.bookings_invoice
DROP CONSTRAINT unique_invoice_no;
-- +goose StatementEnd
