-- +goose Up
-- +goose StatementBegin
alter table tour.permits
    add column tourist_booking_id uuid UNIQUE not null;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
alter table tour.permits
    drop column tourist_booking_id;
-- +goose StatementEnd
