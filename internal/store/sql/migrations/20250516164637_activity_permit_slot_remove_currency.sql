-- +goose Up
-- +goose StatementBegin
alter table tour.activity_permit_slots
drop column currency_id;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
alter table tour.activity_permit_slots
    add column currency_id uuid;
-- +goose StatementEnd
