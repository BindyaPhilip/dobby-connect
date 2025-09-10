-- name: ListConcessionaires :many
select * from tour.concessionaires 
limit $1 offset $2;

-- name: CreateConcessionaire :one
insert into tour.concessionaires (
  name, type
) values (
  @name, @type
) returning *;

-- name: UpdateConcessionaireByID :one
update
  tour.concessionaires
set
  name = @name,
  type = @type
where
  id = @id returning *;

-- name: DeleteConcessionaire :exec
delete from
  tour.concessionaires
where
  id = @id;

-- name: GetConcessionaireById :one
SELECT * FROM tour.concessionaires where id = $1 LIMIT 1;

-- name: CountConcessionairesByName :one
SELECT count(*) FROM tour.concessionaires where name = $1;

-- name: GetConcessionaireByName :one
SELECT * FROM tour.concessionaires where name = $1 LIMIT 1;

-- name: ListConcessionaireDocuments :many
select * from tour.concessionaire_documents
limit $1 offset $2;

-- name: CreateConcessionaireDocument :one
insert into tour.concessionaire_documents (
  concessionaire_id, country_id, issuer_id, document_no, valid_from, valid_to
) values (
  @concessionaire_id,
  @country_id,
  @issuer_id,
  @document_no,
  @valid_from,
  @valid_to
) returning *;

-- name: UpdateConcessionaireDocumentByID :one
update tour.concessionaire_documents
set
  concessionaire_id = @concessionaire_id,
  country_id = @country_id,
  issuer_id = @issuer_id,
  document_no = @document_no,
  valid_from = @valid_from,
  valid_to = @valid_to
where
  id = @id returning *;

-- name: DeleteConcessionaireDocument :exec
delete from tour.concessionaire_documents
where id = @id;


-- name: ListConcessions :many
select * from tour.concessions
limit $1 offset $2 ;

-- name: CreateConcession :one
insert into tour.concessions (
  site_id, concessionaire_id, start_date, end_date
) values (
  @site_id, @concessionaire_id, @start_date, @end_date
) returning * ;

-- name: UpdateConcessionByID :one
update tour.concessions
   set site_id = @site_id,
       concessionaire_id = @concessionaire_id,
       start_date = @start_date,
       end_date = @end_date
where id = @id
returning * ;

-- name: DeleteConcession :exec
delete from tour.concessions
where id = @id ;

-- name: ListConcessionAreas :many
select * from tour.concession_areas
where concession_id = @concession_id
limit $1 offset $2 ;

-- name: CreateConcessionArea :one
insert into tour.concession_areas (
  concession_id, acreage, start_date, end_date, currency_id, ground_rent
) values (
  @concession_id, @acreage, @start_date, @end_date, @currency_id, @ground_rent
) returning * ;

-- name: UpdateConcessionAreaByID :one
update tour.concession_areas
   set concession_id = @concession_id,
       acreage = @acreage,
       start_date = @start_date,
       end_date = @end_date,
       currency_id = @currency_id,
       ground_rent = @ground_rent
where id = @id
returning * ;

-- name: DeleteConcessionArea :exec
delete from tour.concession_areas
where id = @id ;

-- name: ListConcessionFees :many
select * from tour.concession_fees
where concession_id = @concession_id
limit $1 offset $2 ;

-- name: CreateConcessionFee :one
insert into tour.concession_fees (
  concession_id, name, details, percentage, amount, currency_id, start_date, end_date
) values (
  @concession_id, @name, @details, @percentage, @amount, @currency_id, @start_date, @end_date
) returning * ;

-- name: UpdateConcessionFeeByID :one
update tour.concession_fees
   set concession_id = @concession_id,
        name = @name,
        details = @details,
        percentage = @percentage,
        amount = @amount,
        currency_id = @currency_id,
        start_date = @start_date,
        end_date = @end_date
where id = @id
returning * ;

-- name: DeleteConcessionFee :exec
delete from tour.concession_fees
where id = @id ;

