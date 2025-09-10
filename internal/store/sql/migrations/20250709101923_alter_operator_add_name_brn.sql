-- +goose Up
-- +goose StatementBegin
alter table tour.operator add column name text null;
alter table tour.operator add column brn text null;
alter table tour.operator add column phone_number text null;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
alter table tour.operator drop column name;
alter table tour.operator drop column brn;
alter table tour.operator drop column phone_number;
-- +goose StatementEnd
