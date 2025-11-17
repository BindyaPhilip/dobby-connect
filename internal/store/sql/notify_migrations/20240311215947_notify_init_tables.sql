-- +goose Up
-- +goose StatementBegin
create schema if not exists notify;
-- +goose StatementEnd

-- +goose StatementBegin
create or replace function moddatetime() returns trigger language plpgsql as $moddatetime$
    declare
        colname name;
    begin
        if (tg_nargs = 1) then
            colname = tg_argv[0];
        else
            raise exception 'moddatetime(colname) requires one argument';
        end if;

        return json_populate_record(new, json_build_object(colname, now()));
    end;
$moddatetime$;
-- +goose StatementEnd

-- +goose StatementBegin
create table if not exists notify.templates
(
    id         uuid unique not null primary key default gen_random_uuid(),
    key        varchar     not null unique,
    sender     varchar,
    subject    varchar     not null,
    email      text        not null,
    sms        text        not null,
    cc         jsonb       not null             default '[]',
    bcc        jsonb       not null             default '[]',
    created_at timestamp   not null             default now(),
    updated_at timestamp   not null             default now()
);
create or replace trigger tr_updated_at
    before update
    on notify.templates
    for each row
execute procedure moddatetime(updated_at);
-- +goose StatementEnd

-- +goose StatementBegin
create table if not exists notify.template_data
(
    id          uuid unique not null primary key default gen_random_uuid(),
    template_id uuid references notify.templates (id) on delete cascade,
    key         varchar     not null,
    value       text        not null,
    created_at  timestamp   not null             default now(),
    updated_at  timestamp   not null             default now()
);

create unique index if not exists unique_key on notify.template_data (key);
-- +goose StatementEnd

-- +goose StatementBegin
create table if not exists notify.messages
(
    id           uuid unique not null primary key default gen_random_uuid(),
    template_id  uuid        not null references notify.templates(id),
    mediums      jsonb       not null             default '[
      "email",
      "sms"
    ]',
    payload      jsonb       not null             default '{}',
    attachments  jsonb,
    recipients   jsonb       not null,
    cc           jsonb       not null             default '[]',
    bcc          jsonb       not null             default '[]',
    created_at   timestamp   not null             default now(),
    completed_at timestamp,
    failed_at    timestamp,
    error        text
);
-- +goose StatementEnd

-- +goose StatementBegin
create table if not exists notify.outgoing_emails
(
    id           uuid unique not null primary key default gen_random_uuid(),
    message_id   uuid        not null references notify.messages (id),
    sender       varchar     not null,
    recipient    varchar     not null,
    cc           jsonb       not null             default '[]',
    bcc          jsonb       not null             default '[]',
    subject      varchar     not null,
    payload      text        not null,
    attachments  jsonb,
    reference    varchar,
    response     text,
    sent_at      timestamp   not null             default now(),
    delivered_at timestamp,
    read_at      timestamp,
    failed_at    timestamp,
    error        text
);
-- +goose StatementEnd

-- +goose StatementBegin
create table if not exists notify.outgoing_sms
(
    id           uuid unique not null primary key default gen_random_uuid(),
    message_id   uuid        not null references notify.messages (id),
    phone        varchar     not null,
    payload      text        not null,
    response     text,
    reference    varchar,
    sent_at      timestamp   not null             default now(),
    delivered_at timestamp,
    read_at      timestamp,
    failed_at    timestamp,
    error        text
);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop table notify.outgoing_emails;
drop table notify.outgoing_sms;
drop table notify.messages;
drop table notify.template_data;
drop table notify.templates;
drop schema notify;
-- +goose StatementEnd
