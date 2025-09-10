-- name: ListPersons :many
select * from demography.persons limit $1 offset $2 ;

-- name: GetPersonById :one
SELECT * FROM demography.persons where id = $1 LIMIT 1;

-- name: CreatePerson :one
insert into demography.persons (
    nationality_id, first_name, middle_names, last_name, sex, date_born
) values (
    @nationality_id, @first_name, @middle_names, @last_name, @sex, @date_born
) returning * ;

-- name: UpdatePerson :one
update demography.persons
set nationality_id = @nationality_id, 
         first_name = @first_name, 
      middle_names = @middle_names, 
         last_name = @last_name, 
               sex = @sex, 
         date_born = @date_born
where id = @id
  returning * ;

-- name: CreatePersonContact :one
insert into demography.contacts (
    person_id, country_id, type, value
) values (
    @person_id, @country_id, @type, @value
) returning * ;

-- name: UpdatePersonContact :one
update demography.contacts
set country_id = @country_id, type = @type, value = @value
where person_id = @person_id
    returning * ;

-- name: GetPersonContactByPersonId :many
SELECT * FROM demography.contacts where person_id = $1;

-- name: CreatePersonConsideration :one
insert into demography.considerations (
    person_id, remarks
) values (
    @person_id, @remarks
) on conflict (person_id, remarks)
    where revoked_at is null
do update 
    set remarks = excluded.remarks
returning * ;

-- name: UpdatePersonConsideration :one
update demography.considerations
set remarks = @remarks
where person_id = @person_id
    returning * ;

-- name: GetPersonConsiderationByPersonId :one
SELECT * FROM demography.considerations where person_id = $1 LIMIT 1;

-- name: UpdatePersonDocument :one
update demography.documents
set country_id = @country_id, name = @name, type = @type, document_no = @document_no
where person_id = @person_id
    returning * ;

-- name: GetPersonDocumentByPersonId :one
SELECT * FROM demography.documents where person_id = $1 LIMIT 1;

-- name: GetPersonDocumentByDocumentNo :one
SELECT * FROM demography.documents where document_no = $1 LIMIT 1;

-- name: ListPersonsWithDocumentDetails :many
select p.* from demography.persons p
  left join demography.documents d on p.id = d.person_id
where d.document_no = @document_no and d.type = @type ;

-- name: ListPersonsWithContactDetails :many
select p.* from demography.persons p
    left join demography.contacts c on p.id = c.person_id
where c.value = @contact and c.type = @type ;

-- name: CreatePersonDocument :one
insert into demography.documents (
  person_id, country_id, name, type, class, document_no
) values (
  @person_id, @country_id, @name, @type, @class, @document_no
) on conflict (country_id, document_no)
    where ((deactivated_at is null) and (country_id is not null))
do update 
      set name = excluded.name,
          type = excluded.type, 
         class = excluded.class, 
   document_no = excluded.document_no
returning * ;

-- name: CreatePersonDigitalContact :one
insert into demography.contacts (
  person_id, country_id, type, value
) values (
  @person_id, @country_id, @type, @value
) on conflict (type, value)
  where invalidated_at is null and type in ('EMAIL', 'PHONE')
  do update
    set updated_at = current_timestamp
returning * ;
