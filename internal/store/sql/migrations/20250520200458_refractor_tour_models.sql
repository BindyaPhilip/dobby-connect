-- +goose Up
-- +goose StatementBegin
alter table tour.bookings
drop column tourist_category_id;

alter table tour.bookings
    add column status varchar not null;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
alter table tour.bookings
    add column tourist_category_id uuid not null;

alter table tour.bookings
drop column status;
-- +goose StatementEnd
