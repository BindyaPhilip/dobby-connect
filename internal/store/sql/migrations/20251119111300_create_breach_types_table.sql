-- +goose Up
-- +goose StatementBegin
create table IF NOT EXISTS breach_types
(
    id          uuid      default gen_random_uuid() not null
        primary key,
    name        varchar(255)                        not null
        unique,
    description varchar(500),
    status      varchar(8)                          not null
        constraint breach_types_status_check
            check ((status)::text = ANY
                   (ARRAY [('ACTIVE'::character varying)::text, ('INACTIVE'::character varying)::text])),
    created_at  timestamp default now()             not null,
    updated_at  timestamp default now()             not null
);
create index IF NOT EXISTS idx_breach_types_status
    on breach_types (status);

create index IF NOT EXISTS   idx_breach_types_name
    on breach_types (name);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX idx_breach_types_name;
DROP TABLE breach_types;
-- +goose StatementEnd
