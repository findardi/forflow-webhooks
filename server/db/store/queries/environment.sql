-- name: CreateEnvironment :one
insert into environments ( name )
values ($1)
returning *;

-- name: GetEnvironments :many
select * from environments where deleted_at is null
order by created_at asc;

-- name: GetEnvironment :one
select * from environments where deleted_at is null and id = $1;
-- name: DeleteEnvironment :execrows
update environments
set deleted_at = now()
where id = $1 and deleted_at is null;
