-- name: CreateApiKey :one
insert into api_keys 
    (environment_id, name, key_hash, valid_until)
select sqlc.arg(environment_id), sqlc.arg(name), sqlc.arg(key_hash), now() + make_interval(days => sqlc.arg(days)::int)
where exists (
    select 1 from environments
    where id = sqlc.arg(environment_id) and deleted_at is null
)
returning id, name, created_at, valid_until;

-- name: DeleteApiKey :execrows
delete from api_keys
where id = $1;

-- name: DeleteApiKeyByEnvironment :exec
delete from api_keys
where environment_id = $1;

-- name: ListApiKeys :many
select id, name, created_at, valid_until from api_keys
where environment_id = $1
order by created_at asc;

-- name: GetApiKeyEnvironment :one
select environment_id from api_keys
where key_hash = $1 and valid_until > now();
