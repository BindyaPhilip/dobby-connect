-- +goose Up
-- +goose StatementBegin
alter table tour.bookings add column tour_operator_id uuid null;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
alter table tour.bookings drop column tour_operator_id;
-- +goose StatementEnd
