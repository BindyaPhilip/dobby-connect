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

create table if not exists auth.accounts
(
    id               uuid        default gen_random_uuid()                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             not null
        primary key,
    name             varchar(100)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      not null
        unique,
    entity           varchar(20) default 'PUBLIC'::character varying,
    realm            varchar(20) default 'PUBLIC'::character varying                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   not null,
    parent_id        uuid,
    country_id       uuid,
    party_id         uuid,
    access           jsonb       default '{"users": {"logins": {"fails": 5, "verify": ["username", "phone"]}, "domains": [], "sessions": {"tokens": {"roles": {"render": "name"}, "access": "5m", "inactive": "6h", "validity": "72h", "permissions": {"render": "name"}}, "roaming": true, "multiple": true}, "passwordPolicy": {"ban": {"reuse": false, "commonPhrase": false, "dictionaries": ["en"]}, "expire": false, "require": {"numbers": true, "symbols": true, "lowercase": true, "uppercase": true}, "maxLength": 56, "minLength": 8, "expireDuration": "90d"}}, "origin": {"cidr": ["0.0.0.0/0"], "agent": "any", "countries": []}, "portals": []}'::jsonb not null,
    created_by       uuid,
    created_at       timestamp   default CURRENT_TIMESTAMP                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             not null,
    updated_at       timestamp   default CURRENT_TIMESTAMP                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             not null,
    disabled_at      timestamp,
    disabled_until   timestamp,
    disabled_message text
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 'down SQL query';
-- +goose StatementEnd
