-- +goose Up
-- +goose StatementBegin
create table if not exists notify.settings
(
    id         uuid        default gen_random_uuid()           not null
        primary key,
    key        varchar(50)                                     not null
        unique
        constraint settings_key_check
            check ((key)::text ~ '[a-z0-9-]{3,}'::text),
    type       varchar(10) default 'string'::character varying not null,
    value      text                                            not null,
    created_at timestamp   default CURRENT_TIMESTAMP           not null,
    updated_at timestamp   default CURRENT_TIMESTAMP           not null
);

create trigger tr_updated_at
    before update
    on notify.settings
    for each row
execute procedure public.moddatetime('updated_at');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 'down SQL query';
-- +goose StatementEnd
