-- +goose Up
-- +goose StatementBegin
ALTER table tour.bookings_transaction ADD COLUMN prn_status text null;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
ALTER TABLE tour.bookings_transaction DROP COLUMN prn_status;
-- +goose StatementEnd
