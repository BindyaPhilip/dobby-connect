-- name: ListIdentityDocuments :many
SELECT
  enumlabel "label",
  replace(enumlabel, '_', ' ') name
FROM
  pg_catalog.pg_enum
WHERE
  enumtypid = 'demography.document_types' :: regtype;

-- name: ListConcessionaireDocumentIssuers :many
select * from tour.concessionaire_document_issuers limit $1 offset $2;

-- name: CreateConcessionaireDocumentIssuer :one
insert into  tour.concessionaire_document_issuers (
  name, document_label, type
) values   (
  @name, @document_label, @type
) returning *;

-- name: UpdateConcessionaireDocumentIssuerByID :one
update
  tour.concessionaire_document_issuers
set
  name = @name,
  document_label = @document_label,
  type = @type
where
  id = @id returning *;

-- name: DeleteConcessionaireDocumentIssuer :exec
delete from
  tour.concessionaire_document_issuers
where
  id = @id;

-- name: ListDocumentTypes :many
select id, label as name, description from demography.document_types;