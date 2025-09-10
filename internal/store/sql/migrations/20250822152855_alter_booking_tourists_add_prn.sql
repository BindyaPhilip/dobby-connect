-- +goose Up
-- +goose StatementBegin
alter table tour.booking_tourists add column prn text null;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
alter table tour.booking_tourists drop column prn;
-- +goose StatementEnd