-- +goose Up
-- +goose StatementBegin
alter table tour.bookings add column contact_phone text null;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
alter table tour.bookings drop column contact_phone;
-- +goose StatementEnd