-- name: ListCurrencies :many
select * from finance.currencies 
limit $1 offset $2;

-- name: CreateCurrencies :one
insert into finance.currencies (
  name, symbol
) values (
  @name, @symbol
) returning *;

-- name: UpdateCurrenciesByID :one
update
  finance.currencies
set
  name = @name,
  symbol = @symbol
where
  id = @id returning *;

-- name: DeleteCurrencies :exec
delete from
  finance.currencies
where
  id = @id;

-- name: GetCurrencyById :one
SELECT * FROM finance.currencies where id = $1 LIMIT 1;

-- name: GetCurrencyBySymbol :one
SELECT * FROM finance.currencies where symbol = $1 LIMIT 1;

-- name: CountCurrencyByName :one
SELECT count(*) FROM finance.currencies where name = $1;

-- name: CountCurrencyBySymbol :one
SELECT count(*) FROM finance.currencies where symbol = $1;