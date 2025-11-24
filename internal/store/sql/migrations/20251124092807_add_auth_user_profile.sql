-- +goose Up
-- +goose StatementBegin
create schema if not exists auth;
create table if not exists auth.user_profiles
(
    id          uuid      default gen_random_uuid() not null
        primary key,
    user_id     uuid                                not null
        references auth.users,
    person_id   uuid,
        --references demography.persons,
    name        varchar(300)                        not null,
    nickname    varchar(10),
    gender      varchar(10),
        --references demography.sexes,
    avatar_url  varchar(100),
    bio         text,
    verified_at timestamp,
    created_at  timestamp default CURRENT_TIMESTAMP not null,
    updated_at  timestamp default CURRENT_TIMESTAMP not null
);


-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 'down SQL query';
-- +goose StatementEnd
