-- name: CreateEnvironment :one
insert into environments ( name )
values ($1)
returning *;

-- name: GetEnvironments :many
select * from environments where deleted_at is null
order by created_at asc;

-- name: GetEnvironment :one
select * from environments where deleted_at is null and id = $1;