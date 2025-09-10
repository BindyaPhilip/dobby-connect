-- +goose Up
-- +goose StatementBegin
alter table tour.bookings_otp add column action_type text null;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
alter table tour.bookings_otp drop column action_type;
-- +goose StatementEnd
