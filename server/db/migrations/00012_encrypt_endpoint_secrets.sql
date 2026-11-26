-- +goose Up
-- +goose StatementBegin
alter table endpoints
    alter column secret drop default,
    drop constraint endpoints_secret_len_check,
    add constraint endpoints_secret_len_check
        check (octet_length(secret) between 52 and 92),
    drop constraint endpoints_previous_secret_len_check,
    add constraint endpoints_previous_secret_len_check
        check (octet_length(previous_secret) between 52 and 92);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
alter table endpoints
    drop constraint endpoints_previous_secret_len_check,
    add constraint endpoints_previous_secret_len_check
        check (octet_length(previous_secret) between 24 and 64),
    drop constraint endpoints_secret_len_check,
    add constraint endpoints_secret_len_check
        check (octet_length(secret) between 24 and 64),
    alter column secret set default uuid_send(gen_random_uuid()) || uuid_send(gen_random_uuid());
-- +goose StatementEnd
