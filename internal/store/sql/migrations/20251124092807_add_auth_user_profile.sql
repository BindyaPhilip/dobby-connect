-- +goose Up
-- +goose StatementBegin
create schema if not exists auth;

create table if not exists auth.users
(
    id              uuid        default gen_random_uuid()           not null
        primary key,
    country_id      uuid,
    account_id      uuid                                            not null,
    realm           varchar(20) default 'PUBLIC'::character varying not null,
    username        varchar(100)                                    not null,
    phone           varchar(15),
    timezone        varchar     default '+00:00'::character varying not null,
    actions         jsonb       default '[]'::jsonb                 not null,
    email_verify_id uuid,
    phone_verify_id uuid,
    person_id       uuid,
    key             bytea,
    avatar          varchar(100),
    created_at      timestamp   default CURRENT_TIMESTAMP           not null,
    updated_at      timestamp   default CURRENT_TIMESTAMP           not null,
    activated_at    timestamp,
    key_set_at      timestamp,
    disabled_at     timestamp,
    blocked_at      timestamp,
    blocked_until   timestamp,
    blocked_message text,
    archived_at     timestamp
);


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
    id               uuid        default gen_random_uuid()           not null
        primary key,
    name             varchar(100)                                    not null
        unique,
    entity           varchar(20) default 'PUBLIC'::character varying,
    realm            varchar(20) default 'PUBLIC'::character varying not null,
    parent_id        uuid,
    country_id       uuid,
    party_id         uuid,
    access           jsonb       default '{
      "users": {
        "logins": {
          "fails": 5,
          "verify": [
            "username",
            "phone"
          ]
        },
        "domains": [],
        "sessions": {
          "tokens": {
            "roles": {
              "render": "name"
            },
            "access": "5m",
            "inactive": "6h",
            "validity": "72h",
            "permissions": {
              "render": "name"
            }
          },
          "roaming": true,
          "multiple": true
        },
        "passwordPolicy": {
          "ban": {
            "reuse": false,
            "commonPhrase": false,
            "dictionaries": [
              "en"
            ]
          },
          "expire": false,
          "require": {
            "numbers": true,
            "symbols": true,
            "lowercase": true,
            "uppercase": true
          },
          "maxLength": 56,
          "minLength": 8,
          "expireDuration": "90d"
        }
      },
      "origin": {
        "cidr": [
          "0.0.0.0/0"
        ],
        "agent": "any",
        "countries": []
      },
      "portals": []
    }'::jsonb                                                        not null,
    created_by       uuid,
    created_at       timestamp   default CURRENT_TIMESTAMP           not null,
    updated_at       timestamp   default CURRENT_TIMESTAMP           not null,
    disabled_at      timestamp,
    disabled_until   timestamp,
    disabled_message text
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 'down SQL query';
-- +goose StatementEnd
