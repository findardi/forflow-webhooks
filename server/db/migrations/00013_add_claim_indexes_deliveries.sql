-- +goose Up
-- +goose StatementBegin
create index if not exists idx_deliveries_pending_next_attempt_at
    on deliveries (next_attempt_at) where status = 'pending';
create index if not exists idx_deliveries_processing_endpoint_id
    on deliveries (endpoint_id) where status = 'processing';
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop index if exists idx_deliveries_processing_endpoint_id;
drop index if exists idx_deliveries_pending_next_attempt_at;
-- +goose StatementEnd
