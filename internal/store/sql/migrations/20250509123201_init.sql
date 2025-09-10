-- +goose Up

-- +goose StatementBegin
-- these are for reference only
create schema if not exists geo; 
create table if not exists geo.continents
(
    id         uuid      default gen_random_uuid() not null        primary key,
    name       varchar                             not null        unique,
    a2         varchar                             not null        unique,
    a3         varchar                             not null        unique,
    created_at timestamp default CURRENT_TIMESTAMP not null,
    updated_at timestamp default CURRENT_TIMESTAMP not null
);
create table if not exists geo.countries
(
    id           uuid      default gen_random_uuid()              not null        primary key,
    continent_id uuid                                             not null        references geo.continents,
    name         varchar                                          not null        unique,
    a2           varchar                                          not null        unique,
    a3           varchar                                          not null        unique,
    timezone     varchar   default 'UTC+00:00'::character varying not null,
    dial_codes   jsonb     default '[]'::jsonb                    not null,
    capital      varchar,
    flag         varchar,
    created_at   timestamp default CURRENT_TIMESTAMP              not null,
    updated_at   timestamp default CURRENT_TIMESTAMP              not null
);
create table if not exists geo.types
(
    id         uuid      default gen_random_uuid() not null        primary key,
    name       varchar                             not null        unique,
    created_at timestamp default CURRENT_TIMESTAMP not null
);
create table if not exists geo.places
(
    id          uuid      default gen_random_uuid() not null        primary key,
    name        varchar                             not null,
    type_id     uuid                                not null        references geo.types,
    coordinates point,
    country_id  uuid                                not null        references geo.countries,
    parent_id   uuid        references geo.places,
    created_at  timestamp default CURRENT_TIMESTAMP not null
);

-- create unique index if not exists units_name_type_idx
--    on geo.places (name, country_id, type_id)
--    where (parent_id IS NULL);

-- create unique index if not exists units_name_type_with_parent_idx
--    on geo.places (name, country_id, type_id, parent_id)
--    where (parent_id IS NOT NULL);

-- +goose StatementEnd

-- +goose StatementBegin

CREATE SCHEMA IF NOT EXISTS tour;

CREATE SCHEMA IF NOT EXISTS finance;

create schema if not exists geo;

CREATE TYPE tour.reserve_types AS ENUM ('FOREST');

CREATE TYPE tour.concessionaire_types AS ENUM ('INDIVIDUAL', 'AUTHORITY', 'COMPANY');

CREATE TYPE finance.payment_mode AS ENUM (
    'MOBILE_MONEY',
    'AIRTEL_MONEY',
    'VISA',
    'MASTERCARD',
    'WALLET'
    );

CREATE TABLE IF NOT EXISTS tour.reserves
(
    id             uuid UNIQUE PRIMARY KEY     DEFAULT gen_random_uuid(),
    name           varchar UNIQUE     NOT NULL,
    type           tour.reserve_types NOT NULL DEFAULT 'FOREST',
    coordinates    point              NOT NULL DEFAULT '(0.32173,32.61502)',
    area           numeric(10, 2)     NOT NULL,
    description    text,
    suspended_at   timestamp,
    suspend_reason text,
    created_at     timestamp          NOT NULL DEFAULT current_timestamp
);

CREATE TABLE IF NOT EXISTS tour.concessionaires
(
    id             uuid UNIQUE PRIMARY KEY            DEFAULT gen_random_uuid(),
    name           varchar UNIQUE            NOT NULL,
    type           tour.concessionaire_types NOT NULL,
    suspended_at   timestamp,
    suspend_reason text,
    created_at     timestamp                 NOT NULL DEFAULT current_timestamp
);

CREATE TABLE IF NOT EXISTS tour.concessionaire_document_issuers
(
    id             uuid UNIQUE PRIMARY KEY            DEFAULT gen_random_uuid(),
    name           varchar UNIQUE            NOT NULL,
    document_label varchar                   NOT NULL,
    type           tour.concessionaire_types NOT NULL,
    disabled_at    timestamp,
    created_at     timestamp                 NOT NULL DEFAULT current_timestamp
);

CREATE TABLE IF NOT EXISTS tour.concessionaire_documents
(
    id                uuid UNIQUE PRIMARY KEY DEFAULT gen_random_uuid(),
    concessionaire_id uuid,
    country_id        uuid,
    issuer_id         uuid      NOT NULL,
    document_no       varchar   NOT NULL,
    valid_from        date      NOT NULL,
    valid_to          date      NOT NULL,
    verified_at        timestamp,
    deactivated_at    timestamp,
    attachment_id     uuid,
    created_at        timestamp NOT NULL      DEFAULT current_timestamp
);

CREATE TABLE IF NOT EXISTS tour.sites
(
    id          uuid UNIQUE PRIMARY KEY DEFAULT gen_random_uuid(),
    name        varchar UNIQUE NOT NULL,
    location_id uuid           NOT NULL references geo.places,
    reserve_id  uuid           NOT NULL,
    disabled_at timestamp,
    created_at  timestamp      NOT NULL DEFAULT current_timestamp
);

CREATE TABLE IF NOT EXISTS tour.concessions
(
    id                uuid UNIQUE PRIMARY KEY DEFAULT gen_random_uuid(),
    site_id           uuid      NOT NULL,
    concessionaire_id uuid      NOT NULL,
    start_date        date      NOT NULL,
    end_date          date      NOT NULL,
    agreement_id      uuid,
    terminated_at     timestamp,
    created_at        timestamp NOT NULL      DEFAULT current_timestamp
);

CREATE TABLE IF NOT EXISTS tour.concession_areas
(
    id             uuid UNIQUE PRIMARY KEY DEFAULT gen_random_uuid(),
    concession_id  uuid           NOT NULL,
    acreage        numeric(10, 4) NOT NULL,
    start_date     date           NOT NULL,
    end_date       date           NOT NULL,
    currency_id    uuid           NOT NULL,
    ground_rent    numeric(10, 2) NOT NULL,
    agreement_id   uuid,
    suspended_at   timestamp,
    suspend_reason text,
    created_at     timestamp      NOT NULL DEFAULT current_timestamp
);

CREATE TABLE IF NOT EXISTS tour.concession_fees
(
    id            uuid UNIQUE PRIMARY KEY DEFAULT gen_random_uuid(),
    concession_id uuid      NOT NULL,
    name          varchar   NOT NULL,
    details       text,
    percentage    numeric(1, 4),
    amount        numeric(10, 2),
    currency_id   uuid      NOT NULL,
    start_date    date      NOT NULL,
    end_date      date      NOT NULL,
    created_at    timestamp NOT NULL      DEFAULT current_timestamp,
    terminated_at timestamp
);

ALTER TABLE
  tour.concession_fees
ADD
  CONSTRAINT check_percentage_or_amount CHECK (
    percentage IS NOT NULL
    OR amount IS NOT NULL
  );

COMMENT ON CONSTRAINT check_percentage_or_amount ON tour.concession_fees IS 'At least one of percentage or amount must be set.';

CREATE TABLE IF NOT EXISTS tour.categories
(
    id             uuid UNIQUE PRIMARY KEY DEFAULT gen_random_uuid(),
    code           varchar UNIQUE NOT NULL,
    name           varchar UNIQUE NOT NULL,
    description    text,
    currency_id    uuid not null,
    suspended_at   timestamp,
    suspend_reason text,
    created_at     timestamp      NOT NULL DEFAULT current_timestamp
);

CREATE TABLE IF NOT EXISTS tour.category_documents
(
    id             uuid UNIQUE PRIMARY KEY     DEFAULT gen_random_uuid(),
    category_id    uuid               NOT NULL,
    identification  varchar            NOT NULL,
    created_at     timestamp          NOT NULL DEFAULT current_timestamp
);

CREATE TABLE IF NOT EXISTS tour.category_mappings
(
    id          uuid UNIQUE PRIMARY KEY DEFAULT gen_random_uuid(),
    category_id uuid      NOT NULL,
    country_id  uuid,
    created_at  timestamp NOT NULL      DEFAULT current_timestamp
);

CREATE TABLE IF NOT EXISTS tour.activities
(
    id             uuid UNIQUE PRIMARY KEY DEFAULT gen_random_uuid(),
    name           varchar UNIQUE NOT NULL,
    age_limit      int            NOT NULL,
    created_at     timestamp      NOT NULL DEFAULT current_timestamp,
    suspended_at   timestamp,
    suspend_reason text
);

CREATE TABLE IF NOT EXISTS tour.activity_fees
(
    id                  uuid UNIQUE PRIMARY KEY DEFAULT gen_random_uuid(),
    site_id             uuid           NOT NULL,
    activity_id         uuid           NOT NULL,
    tourist_category_id uuid           NOT NULL,
    currency_id         uuid           NOT NULL,
    amount              numeric(10, 2) NOT NULL,
    created_at          timestamp      NOT NULL DEFAULT current_timestamp
);

CREATE TABLE IF NOT EXISTS tour.activity_permit_slots
(
    id                 uuid UNIQUE PRIMARY KEY DEFAULT gen_random_uuid(),
    time_block         varchar   NOT NULL,
    description        text,
    site_id            uuid      NOT NULL,
    activity_id        uuid      NOT NULL,
    currency_id        uuid      NOT NULL,
    daily_permit_limit int,
    age_limit          int,
    created_at         timestamp NOT NULL      DEFAULT current_timestamp,
    suspended_at       timestamp,
    suspend_reason     text
);

CREATE TABLE IF NOT EXISTS tour.permits
(
    id                  uuid UNIQUE PRIMARY KEY DEFAULT gen_random_uuid(),
    visit_date          date      NOT NULL,
    person_id           uuid      NOT NULL,
    identification_id    uuid      NOT NULL,
    site_id             uuid      NOT NULL,
    concessionaire_id   uuid      NOT NULL,
    activity_id         uuid      NOT NULL,
    tourist_category_id uuid      NOT NULL,
    slot_id             uuid      NOT NULL,
    booking_id          uuid      NOT NULL,
    file_id              uuid,
    created_at          timestamp NOT NULL      DEFAULT current_timestamp
);

CREATE TABLE IF NOT EXISTS tour.permit_histories
(
    id            uuid UNIQUE PRIMARY KEY DEFAULT gen_random_uuid(),
    person_id     uuid      NOT NULL,
    permit_id     uuid      NOT NULL,
    change_reason text      NOT NULL,
    created_at    timestamp NOT NULL      DEFAULT current_timestamp
);

CREATE TABLE IF NOT EXISTS tour.bookings
(
    id                  uuid UNIQUE PRIMARY KEY DEFAULT gen_random_uuid(),
    reference           varchar UNIQUE NOT NULL,
    visit_date          date           NOT NULL,
    site_id             uuid           NOT NULL,
    activity_id         uuid           NOT NULL,
    tourist_category_id uuid           NOT NULL,
    slot_id             uuid           NOT NULL,
    visitors            int            NOT NULL DEFAULT '1',
    fee                 numeric(10, 2) NOT NULL,
    total_fee           numeric(20, 2) NOT NULL,
    created_at          timestamp      NOT NULL DEFAULT current_timestamp
);

CREATE TABLE IF NOT EXISTS tour.booking_tourists
(
    id         uuid UNIQUE PRIMARY KEY DEFAULT gen_random_uuid(),
    person_id  uuid      NOT NULL,
    booking_id uuid      NOT NULL,
    email      text      NOT NULL,
    created_at timestamp NOT NULL      DEFAULT current_timestamp
);

CREATE TABLE IF NOT EXISTS finance.currencies
(
    id         uuid UNIQUE PRIMARY KEY DEFAULT gen_random_uuid(),
    name       varchar UNIQUE NOT NULL,
    symbol     varchar UNIQUE NOT NULL,
    created_at timestamp      NOT NULL DEFAULT current_timestamp
);

CREATE TABLE IF NOT EXISTS finance.transactions
(
    id                 uuid UNIQUE PRIMARY KEY       DEFAULT gen_random_uuid(),
    transaction_id     bigint UNIQUE        NOT NULL,
    booking_reference  varchar              NOT NULL,
    gateway_reference  varchar UNIQUE       NOT NULL,
    activity_id        uuid                 NOT NULL,
    site_id            uuid                 NOT NULL,
    payment_mode       finance.payment_mode NOT NULL,
    transaction_medium varchar              NOT NULL,
    amount             numeric(20, 2)       NOT NULL,
    status             varchar              NOT NULL DEFAULT 'PENDING',
    created_at         timestamp            NOT NULL DEFAULT current_timestamp
);

CREATE UNIQUE INDEX ON tour.concessionaire_documents (document_no) where deactivated_at is null;

CREATE UNIQUE INDEX ON tour.concession_fees (concession_id, name);

CREATE UNIQUE INDEX ON tour.category_documents (category_id, identification);

CREATE UNIQUE INDEX ON tour.activity_permit_slots (time_block, site_id, activity_id);

CREATE UNIQUE INDEX ON tour.permit_histories (person_id, permit_id);

CREATE UNIQUE INDEX ON tour.booking_tourists (person_id, booking_id);

ALTER TABLE tour.sites ADD FOREIGN KEY (reserve_id) REFERENCES tour.reserves (id);

ALTER TABLE tour.concessions ADD FOREIGN KEY (site_id) REFERENCES tour.sites (id);

ALTER TABLE tour.concessions ADD FOREIGN KEY (concessionaire_id) REFERENCES tour.concessionaires (id);

ALTER TABLE tour.concession_areas ADD FOREIGN KEY (concession_id) REFERENCES tour.concessions (id);

ALTER TABLE tour.concession_areas ADD FOREIGN KEY (currency_id) REFERENCES finance.currencies (id);

ALTER TABLE tour.concession_fees ADD FOREIGN KEY (concession_id) REFERENCES tour.concessions (id);

ALTER TABLE tour.concession_fees ADD FOREIGN KEY (currency_id) REFERENCES finance.currencies (id);

ALTER TABLE tour.category_documents ADD FOREIGN KEY (category_id) REFERENCES tour.categories (id);

ALTER TABLE tour.category_mappings ADD FOREIGN KEY (category_id) REFERENCES tour.categories (id);

ALTER TABLE tour.category_mappings ADD FOREIGN KEY (country_id) REFERENCES geo.countries (id);

ALTER TABLE tour.activity_fees ADD FOREIGN KEY (site_id) REFERENCES tour.sites (id);

ALTER TABLE tour.activity_fees ADD FOREIGN KEY (activity_id) REFERENCES tour.activities (id);

ALTER TABLE tour.activity_fees ADD FOREIGN KEY (tourist_category_id) REFERENCES tour.categories (id);

ALTER TABLE tour.activity_fees ADD FOREIGN KEY (currency_id) REFERENCES finance.currencies (id);

ALTER TABLE tour.activity_permit_slots ADD FOREIGN KEY (site_id) REFERENCES tour.sites (id);

ALTER TABLE tour.activity_permit_slots ADD FOREIGN KEY (activity_id) REFERENCES tour.activities (id);

ALTER TABLE tour.activity_permit_slots ADD FOREIGN KEY (currency_id) REFERENCES finance.currencies (id);

ALTER TABLE tour.permits ADD FOREIGN KEY (site_id) REFERENCES tour.sites (id);

ALTER TABLE tour.permits ADD FOREIGN KEY (concessionaire_id) REFERENCES tour.concessionaires (id);

ALTER TABLE tour.permits ADD FOREIGN KEY (activity_id) REFERENCES tour.activities (id);

ALTER TABLE tour.permits ADD FOREIGN KEY (tourist_category_id) REFERENCES tour.categories (id);

ALTER TABLE tour.permits ADD FOREIGN KEY (slot_id) REFERENCES tour.activity_permit_slots (id);

ALTER TABLE tour.permits ADD FOREIGN KEY (booking_id) REFERENCES tour.bookings (id);

ALTER TABLE tour.permit_histories ADD FOREIGN KEY (permit_id) REFERENCES tour.permits (id);

ALTER TABLE tour.bookings ADD FOREIGN KEY (site_id) REFERENCES tour.sites (id);

ALTER TABLE tour.bookings ADD FOREIGN KEY (activity_id) REFERENCES tour.activities (id);

ALTER TABLE tour.bookings ADD FOREIGN KEY (tourist_category_id) REFERENCES tour.categories (id);

ALTER TABLE tour.bookings ADD FOREIGN KEY (slot_id) REFERENCES tour.activity_permit_slots (id);

ALTER TABLE tour.booking_tourists ADD FOREIGN KEY (booking_id) REFERENCES tour.bookings (id);

ALTER TABLE finance.transactions ADD FOREIGN KEY (activity_id) REFERENCES tour.activities (id);

ALTER TABLE finance.transactions ADD FOREIGN KEY (site_id) REFERENCES tour.sites (id);

alter table tour.categories
    add foreign key (currency_id) references finance.currencies (id);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP SCHEMA IF EXISTS finance cascade;

DROP SCHEMA IF EXISTS tour cascade;
-- +goose StatementEnd
