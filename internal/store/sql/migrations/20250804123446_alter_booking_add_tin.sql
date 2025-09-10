-- +goose Up
-- +goose StatementBegin
alter table tour.bookings add column tin text null;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
alter table tour.bookings drop column tin;
-- +goose StatementEnd