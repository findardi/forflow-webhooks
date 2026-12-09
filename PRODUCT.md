# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Users

- Developer integrators: backend engineers who use Forflow to send webhooks to their own customers. They register applications and endpoints, and later debug failed deliveries.
- The builder of Forflow: the project owner is the first daily user while the API grows. The dashboard is built for integrators, but it must also work as a practical tool for driving the API during development.

## Product Purpose

Forflow is webhooks as a service. It delivers webhooks reliably for other applications: queues, retries, idempotency, signing, and observability. The dashboard lets a developer manage what Forflow delivers and to where. Success: a developer can set up an application and its endpoints in seconds and can trust what the dashboard shows.

## Positioning

Undecided. Forflow is a learning project that targets the same job as hosted webhook platforms. Do not claim scale, customers, uptime, or features that the API does not have.

## Operating Context

- Not multi-tenant from the user's view. On first login, Forflow creates an organization for the user automatically. There is no org switcher.
- Planned hierarchy (docs/data-model/01-tenancy-erd.png): organization 1:N environments 1:N applications. Users join organizations through user members.
- Core pipeline (docs/data-model/02-core-erd.png): applications own endpoints and messages. A message fans out to deliveries (one per endpoint), and each delivery has attempts (one per HTTP try).

## Capabilities and Constraints

API available today (Go, `server/internal/app/app.go`):

- `POST /environments` with `{ name }`. Name is required, trimmed, max 100 characters. 400 on invalid name.
- `GET /environments`. Lists environments, oldest first. `GET /environments/{envID}`: one environment; 400 invalid ID, 404 not found.
- `POST /environments/{envID}/applications` with `{ name }`. Same name rules. 400 invalid name or environment ID, 404 environment not found or deleted.
- `GET /environments/{envID}/applications`. Lists the environment's applications, oldest first.
- `DELETE /environments/{envID}`. Soft delete, in one transaction with its applications and their endpoints. Pending deliveries of those endpoints become `canceled`; messages, attempts, and settled deliveries stay. 400 invalid ID, 404 not found or already deleted.
- `POST /applications/{appID}/endpoints` with `{ url }`. Returns `{ secret, result }`: the `whsec_` signing secret, shown only in this response, and the endpoint. 400 invalid URL or app ID, 404 application not found, 409 endpoint URL already exists for that application.
- `GET /applications/{appID}/endpoints`. Lists endpoints, oldest first. Never includes the secret.
- `POST /applications/{appID}/endpoints/{endpointID}/secret/rotate`. Returns `{ secret }`, the new signing secret, shown only in this response. The previous secret keeps signing for 24 hours; rotating again inside that window ends it immediately. 400 invalid ID, 404 endpoint not found or deleted.
- `DELETE /applications/{appID}` and `DELETE /applications/{appID}/endpoints/{endpointID}`. Soft delete; deleting an application deletes its endpoints. Either way, pending deliveries of the removed endpoints become `canceled`; succeeded and failed stay.
- `POST /applications/{appID}/messages` with `Authorization: Bearer <api key>` (scheme case-insensitive) and `{ payload }` (any JSON value except null, request body under 4 KB). Creates one `pending` delivery per live endpoint in the same transaction. 401 key missing, unknown, or expired; 400 invalid payload or app ID; 404 application not found or not in the key's environment.
- `GET /applications/{appID}/endpoints/{endpointID}/messages`. Messages delivered to that endpoint with their `delivery_status` (`pending`, `succeeded`, `failed`, `canceled`), oldest first.
- `GET /applications/{appID}/messages`. One row per delivery of the application's messages (`delivery_id`, `delivery_status`, `endpoint_url`), oldest first, deleted endpoints included. A message with no delivery appears once with those fields null.
- `GET /applications/{appID}/deliveries/{deliveryID}`. One delivery: `status` (`pending`, `processing`, `succeeded`, `failed`, `canceled`), `attempt_count` (every send, success included), `next_attempt_at`, `created_at`, `updated_at`, `endpoint_url`, `message_id`, `payload`. 400 invalid ID, 404 when the delivery does not belong to the application.
- `GET /applications/{appID}/deliveries/{deliveryID}/attempts`. One row per HTTP try, oldest first: `response_status` when the endpoint replied, otherwise `error_kind` (`dns`, `timeout`, `conn_refused`, `invalid_request`, `other`). Same 400/404 rules.
- `POST /environments/{envID}/api-keys` with `{ name, expired_in }`; `expired_in` is one of `7days`, `30days`, `90days`, `120days`. Returns `{ id, name, created_at, valid_until, key }`; the `ff_` key appears only in this response (the API stores a SHA-256 hash). 400 invalid name, expiry, or environment ID; 404 environment not found or deleted.
- `GET /environments/{envID}/api-keys`. Lists keys (`id`, `name`, `created_at`, `valid_until`), oldest first, expired ones included. Never includes the key or hash.
- `DELETE /api-keys/{keyID}`. Revoke: hard delete. 400 invalid ID, 404 not found. Deleting an environment deletes its keys in the same transaction.
- Both message lists also return `delivery_id`.
- JSON responses use snake_case. Errors are plain text bodies.
- Records: environment `id` (UUIDv7), `name`, `created_at`, `deleted_at`. Application `id` (UUIDv7), `environment_id`, `name`, `created_at`, `deleted_at`. Endpoint `id`, `application_id`, `url`, `created_at`. Message `id`, `application_id`, `payload`, `created_at`.

Scope rules:

- The dashboard covers only the APIs above. Do not design screens or fake data for event types until the API exists. API keys guard only message creation; every other route stays open until dashboard login exists.
- No auth for now. Login and the auto-created organization come later. Environments have no rename yet.
- No update endpoints exist yet. A separate worker process sends pending deliveries and retries failures on a schedule, up to 7 attempts.

Stack: SvelteKit (Svelte 5 runes), TypeScript, Bun, Vite. Prettier: tabs, single quotes, no trailing commas, width 100.

## Evidence on Hand

- ERD images in `docs/data-model/`.
- No logo, brand assets, customers, testimonials, or metrics. Do not invent them.

## Product Principles

1. Show only what is real. Every screen maps to a working API call.
2. Developer-first: IDs, URLs, and timestamps are primary content, easy to read and copy.
3. Fast setup: creating an application or endpoint takes one short form.
4. Grow by addition: the layout must take environments, messages, and deliveries later without a rebuild.
