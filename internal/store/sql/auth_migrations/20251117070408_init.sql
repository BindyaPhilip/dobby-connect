-- +goose Up
-- +goose StatementBegin
create schema if not exists auth;
-- +goose StatementEnd

-- +goose Up
-- +goose StatementBegin
create sequence auth.permission_alias_seq
    minvalue 0;

alter sequence auth.permission_alias_seq owner to postgres;

create sequence auth.role_alias_seq
    minvalue 0;

create type auth.token_type as enum ('verification', 'recovery', 'invitation');

create table auth.realms
(
    id          varchar(20)                         not null
        primary key
        constraint check_id_format
            check ((id)::text ~ '^[A-Z]+(_[A-Z]+)*$'::text),
    description text,
    encryption  varchar(50),
    signing_key bytea,
    created_at  timestamp default CURRENT_TIMESTAMP not null,
    disabled_at timestamp
);

create table auth.accounts
(
    id               uuid        default gen_random_uuid()                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             not null
        primary key,
    name             varchar(100)                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                      not null
        unique,
    entity           varchar(20) default 'PUBLIC'::character varying                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   not null,
    realm            varchar(20) default 'PUBLIC'::character varying                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                   not null
        references realms,
    parent_id        uuid
        references accounts,
    country_id       uuid                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                              not null,
    party_id         uuid,
    access           jsonb       default '{"users": {"logins": {"fails": 5, "verify": ["username", "phone"]}, "domains": [], "sessions": {"tokens": {"roles": {"render": "name"}, "access": "5m", "inactive": "6h", "validity": "72h", "permissions": {"render": "name"}}, "roaming": true, "multiple": true}, "passwordPolicy": {"ban": {"reuse": false, "commonPhrase": false, "dictionaries": ["en"]}, "expire": false, "require": {"numbers": true, "symbols": true, "lowercase": true, "uppercase": true}, "maxLength": 56, "minLength": 8, "expireDuration": "90d"}}, "origin": {"cidr": ["0.0.0.0/0"], "agent": "any", "countries": []}, "portals": []}'::jsonb not null,
    created_by       uuid,
    created_at       timestamp   default CURRENT_TIMESTAMP                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             not null,
    updated_at       timestamp   default CURRENT_TIMESTAMP                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                                             not null,
    disabled_at      timestamp,
    disabled_until   timestamp,
    disabled_message text
);

create unique index accounts_name_country_id_idx
    on auth.accounts (name, country_id);

create unique index idx_entity_account_purpose
    on auth.accounts (entity, realm, party_id, parent_id)
    where ((party_id IS NOT NULL) AND (parent_id IS NOT NULL));

create unique index idx_parent_entity_account_purpose
    on auth.accounts (entity, realm, party_id)
    where ((party_id IS NOT NULL) AND (parent_id IS NULL));

create index idx_account_access
    on auth.accounts using gin (access jsonb_path_ops);
-- +goose StatementEnd