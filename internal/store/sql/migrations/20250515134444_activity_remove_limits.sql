-- +goose Up
-- +goose StatementBegin
alter table tour.activities
    drop column age_limit;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
alter table tour.activities
    add column age_limit int;
-- +goose StatementEnd
