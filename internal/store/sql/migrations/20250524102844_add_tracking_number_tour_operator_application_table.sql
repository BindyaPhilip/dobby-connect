-- +goose Up
-- +goose StatementBegin
alter table tour.operator_application
    add column tracking_number varchar not null;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
alter table tour.operator_application
drop column tracking_number;
-- +goose StatementEnd
