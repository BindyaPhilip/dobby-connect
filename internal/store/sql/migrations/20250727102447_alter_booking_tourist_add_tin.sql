-- +goose Up
-- +goose StatementBegin
alter table tour.booking_tourists add column tin text null;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
alter table tour.booking_tourists drop column tin;
-- +goose StatementEnd
