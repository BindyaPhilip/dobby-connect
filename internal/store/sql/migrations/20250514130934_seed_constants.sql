-- +goose Up
-- +goose StatementBegin
insert into tour.concessionaire_document_issuers (name, document_label, type)
values  ('Uganda Registration Service Bureau', 'Business Registration Number (BRN)', 'COMPANY'),
        ('National Identity Document Authority', 'National ID Number (NIN)', 'INDIVIDUAL'),
        ('Government of Uganda', 'MDA ID', 'AUTHORITY')
        on conflict (name) do update set created_at = current_timestamp ;
-- +goose StatementEnd

-- +goose StatementBegin
insert into finance.currencies (symbol, name)
    values ('UGX', 'Uganda Shilling'),
           ('USD', 'United States Dollar')
        on conflict (name) do update set created_at = current_timestamp ;
-- +goose StatementEnd

-- +goose StatementBegin
with usd as (select id from finance.currencies where symbol = 'USD'),
     ugx as (select id from finance.currencies where symbol = 'UGX')
     insert into tour.categories (currency_id, code, name)
     values ((select id from ugx), 'UGANDAN', 'Ugandan Citizen'),
            ((select id from ugx), 'EAST_AFRICAN', 'East African Citizen'),
            ((select id from usd), 'LOCAL_FOREIGNER', 'Foreign Resident'),
            ((select id from usd), 'FOREIGNER', 'Foreigner')
    on conflict (name)
    do update
      set created_at = current_timestamp ;
-- +goose StatementEnd

-- +goose StatementBegin
with ug as (select id from tour.categories where code = 'UGANDAN'),
    eac as (select id from tour.categories where code = 'EAST_AFRICAN'),
    lfn as (select id from tour.categories where code = 'LOCAL_FOREIGNER'),
     fn as (select id from tour.categories where code = 'FOREIGNER')
insert into tour.category_documents (category_id, identification)
       values ((select id from ug), 'NATIONAL_ID'),
              ((select id from eac), 'NATIONAL_ID'),
              ((select id from eac), 'PASSPORT'),
              ((select id from eac), 'DIPLOMATIC_CARD'),
              ((select id from eac), 'REFUGEE_ID'),
              ((select id from lfn), 'PASSPORT'),
              ((select id from lfn), 'REFUGEE_ID'),
              ((select id from lfn), 'DIPLOMATIC_CARD'),
              ((select id from lfn), 'VISA'),
              ((select id from fn), 'PASSPORT'),
              ((select id from fn), 'DIPLOMATIC_CARD'),
              ((select id from fn), 'VISA') 
  on conflict (category_id, identification) do update set created_at = current_timestamp ;
-- +goose StatementEnd



-- +goose StatementBegin
with ug as (select id from tour.categories where code = 'UGANDAN'),
    eac as (select id from tour.categories where code = 'EAST_AFRICAN')
    insert into tour.category_mappings (category_id, country_id) 
    select ct.id, cn.id from geo.countries cn cross join ug ct 
    where cn.a2 = 'UG'
    union 
    select ct.id, cn.id from geo.countries cn cross join eac ct 
    where cn.a2 in ('UG', 'KE', 'TZ', 'RW', 'BI');
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT 'down SQL query';
-- +goose StatementEnd