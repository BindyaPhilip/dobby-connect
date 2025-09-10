-- +goose Up
-- +goose StatementBegin
create schema if not exists demography;

create table if not exists demography.sexes
(
  id            varchar(10) unique not null primary key,
  description   text           not null    default '',
  created_at    timestamp      not null    default current_timestamp,
  constraint check_id_format check (id ~ '^[A-Z]+(_[A-Z]+)*$')
);

create table if not exists demography.document_types
(
  id            varchar(20) unique not null primary key,
  label         text           not null    default '',
  description   text           not null    default '',
  created_at    timestamp      not null    default current_timestamp,
  constraint check_id_format check (id ~ '^[A-Z]+(_[A-Z]+)*$')
);

create table if not exists demography.contact_types (
  id varchar(30) unique not null primary key,
  description    text      not null default '',
  created_at     timestamp not null default current_timestamp,
  constraint check_id_format check (id ~ '^[A-Z]+(_[A-Z]+)*$')
);
-- +goose StatementEnd

-- +goose StatementBegin
create table if not exists demography.persons
(
  id             uuid unique    primary key default gen_random_uuid(),
  nationality_id uuid           references geo.countries,
  first_name      varchar(20)        not null,
  middle_names   varchar(50),
  last_name      varchar(20)        not null,
  sex            varchar(10)    not null references demography.sexes,
  date_born      date,
  date_died      date,
  verified_at     timestamp,
  disabled_at    timestamp,
  created_at     timestamp      not null    default current_timestamp,
  updated_at     timestamp      not null    default current_timestamp,
  constraint check_valid_lifetime check (date_died is null or date_died >= date_born),
  constraint check_verified_at check (
    verified_at is null or 
    (nationality_id is not null and date_born is not null)
  )
);

create table if not exists demography.contacts
(
  id             uuid unique             primary key    default gen_random_uuid(),
  person_id      uuid                    not null references demography.persons,
  country_id     uuid                    references geo.countries,
  type           varchar(30)             not null references demography.contact_types,
  value          varchar(80)             not null,
  verified_at     timestamp,
  created_at     timestamp               not null default current_timestamp,
  updated_at     timestamp               not null default current_timestamp,
  invalidated_at timestamp,
  constraint country_required_before_verification check (
    verified_at is null or country_id is not null
  )
);

create unique index if not exists person_contact_value_idx 
    on demography.contacts (type, value)
where invalidated_at is null and type in ('EMAIL', 'PHONE');

create table if not exists demography.documents
(
  id             uuid unique primary key default gen_random_uuid(),
  person_id      uuid        references demography.persons not null,
  country_id     uuid        references geo.countries,
  name           varchar(100)       not null,
  type           varchar(30) not null references demography.document_types,
  class          varchar(20)        not null      default 'DEFAULT',
  document_no    varchar(50)        not null,
  no_regex       varchar(100),
  file_id         varchar(100),
  valid_from     date,
  valid_to       date,
  verified_at     timestamp,
  deactivated_at timestamp,
  created_at     timestamp   not null      default current_timestamp,
  updated_at     timestamp   not null      default current_timestamp,
  constraint check_valid_dates check (valid_to is null or valid_to >= valid_from),
  constraint check_verified_at check (
    verified_at is null or 
    (country_id is not null and valid_from is not null and valid_to is not null)
  )
);
create unique index if not exists country_document_no_idx 
    on demography.documents (country_id, document_no)
where deactivated_at is null and country_id is not null;

create table if not exists demography.considerations
(
    id                uuid UNIQUE PRIMARY KEY DEFAULT gen_random_uuid(),
    person_id         uuid not null references demography.persons,
    remarks           text      NOT NULL,
    created_at        timestamp NOT NULL      DEFAULT current_timestamp,
    revoked_at        timestamp,
    revocation_reason text
);
create unique index if not exists person_considerations 
    on demography.considerations(person_id, remarks)
where
  revoked_at is null;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
select 'these were for reference only'
-- +goose StatementEnd
