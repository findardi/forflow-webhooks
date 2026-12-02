-- name: CreateApplication :one
insert into applications
    (name, environment_id)
select sqlc.arg(name), sqlc.arg(environment_id)
where exists (
    select 1 from environments
    where id = sqlc.arg(environment_id) and deleted_at is null
)
returning *;

-- name: ListApplications :many
select * from applications
where deleted_at is null
and environment_id = $1
order by created_at asc;

-- name: DeleteApplication :execrows
update applications
set deleted_at = now()
where id = $1 and deleted_at is null;

-- name: DeleteApplicationsByEnvironment :exec
update applications
set deleted_at = now()
where environment_id = $1 and deleted_at is null;
