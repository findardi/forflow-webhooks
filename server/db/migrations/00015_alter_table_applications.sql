-- +goose Up
-- +goose StatementBegin
alter table applications
    add column environment_id uuid not null references environments(id);

create index if not exists idx_applications_environment_id on
    applications (environment_id);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop index if exists idx_applications_environment_id;

alter table applications
    drop column environment_id;
-- +goose StatementEnd
