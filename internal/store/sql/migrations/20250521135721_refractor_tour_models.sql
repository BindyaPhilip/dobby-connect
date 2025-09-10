-- +goose Up
-- +goose StatementBegin
alter table tour.booking_tourists
    add column amount numeric(10, 2) null;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
alter table tour.booking_tourists
drop column amount;
-- +goose StatementEnd
