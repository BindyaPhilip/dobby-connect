-- +goose Up
-- +goose StatementBegin
alter table applications
    alter column status type varchar(50) using status::varchar(50);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
alter table applications
    alter column status type varchar(16) using status::varchar(16);
-- +goose StatementEnd
