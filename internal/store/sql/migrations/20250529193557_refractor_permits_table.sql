-- +goose Up
-- +goose StatementBegin
alter table tour.permits
    drop column person_id;

alter table tour.permits
    drop column identification_id;

alter table tour.permits
    drop column site_id;

alter table tour.permits
    drop column concessionaire_id;

alter table tour.permits
    drop column activity_id;

alter table tour.permits
    drop column tourist_category_id;

alter table tour.permits
    drop column slot_id;

alter table tour.permits
    add column permit_number varchar not null;

alter table tour.permits
    add column ref_number varchar not null;

alter table tour.permits
    add column visitor_name varchar not null;

alter table tour.permits
    add column visit_category varchar not null;

alter table tour.permits
    add column nationality varchar not null;

alter table tour.permits
    add column visitor_id_type varchar not null;

alter table tour.permits
    add column eco_tourism_site varchar not null;

alter table tour.permits
    add column product varchar not null;

alter table tour.permits
    add column visit_duration varchar not null;

alter table tour.permits
    add column total_fee_paid numeric(10, 2) not null;

alter table tour.permits
    add column description varchar not null;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
alter table tour.permits
    add column person_id uuid not null;

alter table tour.permits
    add column identification_id uuid not null;

alter table tour.permits
    add column site_id uuid not null;

alter table tour.permits
    add column concessionaire_id uuid not null;

alter table tour.permits
    add column activity_id uuid not null;

alter table tour.permits
    add column tourist_category_id uuid not null;

alter table tour.permits
    add column slot_id uuid not null;


alter table tour.permits
    drop column permit_number;

alter table tour.permits
   drop column ref_number;

alter table tour.permits
drop column visitor_name;

alter table tour.permits
drop column visit_category;

alter table tour.permits
drop column nationality;

alter table tour.permits
drop column visitor_id_type;

alter table tour.permits
drop column eco_tourism_site;

alter table tour.permits
drop column product;

alter table tour.permits
drop column visit_duration;

alter table tour.permits
drop column total_fee_paid;

alter table tour.permits
drop column description;
-- +goose StatementEnd
