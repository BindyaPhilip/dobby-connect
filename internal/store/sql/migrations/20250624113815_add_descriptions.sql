-- +goose Up
-- +goose StatementBegin
alter table tour.sites add column description text null;
alter table tour.activities add column description text null;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
alter table tour.sites drop column description;
alter table tour.activities drop column description;
-- +goose StatementEnd
