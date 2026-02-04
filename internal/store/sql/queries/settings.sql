-- name: CreateSystemSetting :one
insert into settings (
    type, key, value
) values (
             @type, @key, @value
         ) on conflict (key)
    do update
    set type = excluded.type,
        value = excluded.value
returning *;

-- name: GetSettingByID :one
select * from settings
where id = @id
limit 1;

-- name: GetSettingByKey :one
select * from settings
where key = @key
limit 1;

-- name: GetSettingsByKeys :many
select * from settings
where key = any(@keys::varchar[]) ;

-- name: UpdateSettingByID :one
update settings
set
    type = @type,
    key = @key,
    value = @value
where id = @id
returning *;

-- name: DeleteSettingByID :exec
delete from settings
where id = @id;

-- name: ListSettings :many
select * from settings
limit $1 offset $2;

-- name: ListAllSettings :many
select * from settings;
