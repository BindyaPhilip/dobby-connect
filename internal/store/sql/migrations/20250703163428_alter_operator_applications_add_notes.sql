-- +goose Up
-- +goose StatementBegin
alter table tour.operator_application add column notes text null;
alter table tour.operator add column email text null;
create unique index if not exists unique_operator_email 
    on tour.operator (email) where email is not null;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
alter table tour.operator_application drop column notes;
alter table tour.operator drop column email;

-- +goose StatementEnd
