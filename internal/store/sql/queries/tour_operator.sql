-- name: CreateTourOperatorApplication :one
insert into tour.operator_application (
    tracking_number, name, email, phone_number, brn, incorporation_date, utb_license_number
) values (
    @tracking_number, @name, @email, @phone_number, @brn, @incorporation_date, @utb_license_number
) returning * ;

-- name: CreateTourOperatorApplicationDocument :one
insert into tour.operator_application_documents (
    application_id, country_id, name, document_type, document_no
) values (
   @application_id, @country_id, @name, @document_type, @document_no
) returning * ;

-- name: GetTourOperatorApplicationById :one
select * from tour.operator_application where id = $1 LIMIT 1;

-- name: CountTourOperatorApplicationByBrn :one
select count(*) from tour.operator_application where brn = $1;

-- name: CountTourOperatorApplications :one
select count(*) from tour.operator_application;

-- name: CountTourOperatorApplicationsByTrackingNumber :one
select count(*) from tour.operator_application where tracking_number = $1;

-- name: UpdateTourOperatorApplicationStatus :one
update tour.operator_application
set status = @status, remarks = @remarks, notes = @notes
where id = @id
    returning * ;

-- name: CountTourOperatorApplicationsWithFilter :one
SELECT COUNT(*) from tour.operator_application b
where b.tracking_number ilike concat('%', @tracking_number::varchar, '%')
  and b.name ilike concat('%', @name::varchar, '%')
  and b.email ilike concat('%', @email::varchar, '%')
  and b.brn ilike concat('%', @brn::varchar, '%')
  and (
    (sqlc.narg('start_date')::DATE IS NULL OR b.created_at >= sqlc.narg('start_date')::DATE + INTERVAL '1 day')
    AND
    (sqlc.narg('end_date')::DATE IS NULL OR b.created_at < (sqlc.narg('end_date')::DATE + INTERVAL '1 day'))
  )
  and b.status ilike concat('%', @status::varchar, '%');

-- name: ListTourOperatorApplicationsWithFilter :many
select * from tour.operator_application b
where b.tracking_number ilike concat('%', @tracking_number::varchar, '%')
  and b.name ilike concat('%', @name::varchar, '%')
  and b.email ilike concat('%', @email::varchar, '%')
  and b.brn ilike concat('%', @brn::varchar, '%')
  and (
    (sqlc.narg('start_date')::DATE IS NULL OR b.created_at >= sqlc.narg('start_date')::DATE + INTERVAL '1 day')
    AND
    (sqlc.narg('end_date')::DATE IS NULL OR b.created_at < (sqlc.narg('end_date')::DATE + INTERVAL '1 day'))
  )
  and b.status ilike concat('%', @status::varchar, '%')
order by b.created_at desc
    limit $1 offset $2;

-- name: SelectTourOperatorApplicationsByStatus :many
select * from tour.operator_application where status = $1 order by created_at desc limit $2;

-- name: CreateTourOperator :one
insert into tour.operator (
    user_id, utb_license_number, email, name, brn, phone_number
) values (
    @user_id, @utb_license_number, @email, @name, @brn, @phone_number
) returning * ;

-- name: CountTourOperatorsWithFilter :one
SELECT COUNT(*) from tour.operator b
where b.utb_license_number ilike concat('%', @utb_license_number::varchar, '%')
  and b.email ilike concat('%', @email::varchar, '%')
  and (
    (sqlc.narg('start_date')::DATE IS NULL OR b.created_at >= sqlc.narg('start_date')::DATE + INTERVAL '1 day')
    AND
    (sqlc.narg('end_date')::DATE IS NULL OR b.created_at < (sqlc.narg('end_date')::DATE + INTERVAL '1 day')));

-- name: ListTourOperatorsWithFilter :many
select * from tour.operator b
where b.utb_license_number ilike concat('%', @utb_license_number::varchar, '%')
  and b.email ilike concat('%', @email::varchar, '%')
  and (
    (sqlc.narg('start_date')::DATE IS NULL OR b.created_at >= sqlc.narg('start_date')::DATE + INTERVAL '1 day')
    AND
    (sqlc.narg('end_date')::DATE IS NULL OR b.created_at < (sqlc.narg('end_date')::DATE + INTERVAL '1 day'))
  )
order by b.created_at desc
    limit $1 offset $2;