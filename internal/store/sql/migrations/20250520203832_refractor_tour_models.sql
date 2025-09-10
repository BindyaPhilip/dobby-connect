-- +goose Up
-- +goose StatementBegin
alter table tour.booking_tourists
    add column visitor_category_id uuid not null;

alter table tour.booking_tourists
    add column visitor_type varchar not null;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
alter table tour.booking_tourists
drop column visitor_category_id;

alter table tour.booking_tourists
drop column visitor_type;
-- +goose StatementEnd
