-- +goose Up
-- +goose StatementBegin
create table if not exists api_keys(
    id uuid primary key default uuidv7(),
    environment_id uuid not null references environments(id),
    name text not null,
    key_hash bytea not null unique,
    created_at timestamptz not null default now(),
    valid_until timestamptz not null
);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop table if exists api_keys;
-- +goose StatementEnd
