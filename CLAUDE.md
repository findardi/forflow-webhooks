# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project

Forflow: webhooks-as-a-service learning project. It delivers webhooks reliably on behalf of other applications (queues, retries, idempotency, signing, observability). Status: design / early scaffolding. There is no Go source, no HTTP server, and no test suite yet.

Monorepo layout:
- `server/`: Go backend (module `github.com/findardi/forflow-webhooks/server`). Postgres through sqlc + pgx/v5. Goose for migrations.
- `web/`: SvelteKit dashboard (Svelte 5, TypeScript, Bun, Vite). Runes mode is forced for all project files in `vite.config.ts`.
- `docs/data-model/`: ERD images. These are the source of truth for the schema until migrations exist.
- `deploy/`, `.github/workflows/`: empty placeholders.

## Learning approach

This is a learning project, not a production product. Build one stage at a time.

- Design only for the current stage. Do not propose solutions for components that do not exist yet (worker, retry, backoff, leases, indexes for future queries, and so on).
- Let problems appear first. The user wants to hit an issue, then design the fix. Do not solve problems in advance.
- Keep schemas and code minimal. Add a column, status, or table only when the current stage needs it.
- Do not name or hint at later problems. The user finds them by running the code.

## Comments

- Do not add comments that justify or explain your own solution (for example, "why this fix is needed"). Put that reasoning in the chat, not in the code.
- Do not add comments to about 99% of code. Add one only when the code cannot show a non-obvious constraint by itself (for example, a concurrency or ordering rule).

## Setup

Required tools: `go`, `bun`, `docker`, `goose`, `sqlc`, `golangci-lint`, `google-chrome-stable`. Playwright is a dev dependency of `web/`.

```sh
cp env.example .env   # Makefile includes .env; DATABASE_URL, GOOSE_DRIVER, GOOSE_MIGRATION_DIR come from it
make db-up            # Postgres 18 on localhost:5433 (compose.dev.yaml)
cd web && bun install
```

## Commands

Run all `make` targets from the repo root.

| Task | Command |
|------|---------|
| Start / stop dev DB | `make db-up` / `make db-down` |
| New migration | `make migrate-create name=<name>` (goose, SQL, sequential numbering via `-s`) |
| Apply / roll back / status | `make migrate-up` / `make migrate-down` / `make migrate-status` |
| Generate Go DB code | `make generate` (runs `sqlc generate` in `server/`) |
| Format | `make format` (gofmt + prettier) |
| Lint | `make lint` (`go mod tidy -diff`, `golangci-lint run`, prettier check, `svelte-check`) |
| Web dev server | `cd web && bun run dev` |
| Web type check | `cd web && bun run check` |

## Database workflow

- Migrations go in `server/db/migrations/`. sqlc reads the same directory as its schema, so every migration changes the generated types.
- Hand-written queries go in `server/db/store/queries/*.sql`. Generated code goes to `server/db/store/sqlc/` (package `sqlc`). Never edit the generated files. Change the SQL and run `make generate`.
- After a schema change: `make migrate-create`, write the up/down SQL, `make migrate-up`, then `make generate`.

## Domain model (from `docs/data-model/`)

Tenancy:
- `organizations` 1:N `environments` 1:N `applications`
- `users` N:M `organizations` through `user_members`

Core delivery pipeline:
- `environments` own `api_keys` (N:1) and `event_types` (1:N).
- `applications` own `endpoints` (subscriber URLs) and `messages` (events sent in by the customer).
- `messages` 1:N `deliveries`; `endpoints` 1:N `deliveries`. One delivery = one message routed to one endpoint.
- `deliveries` 1:N `attempts`. One row per HTTP try; retries create new attempts.

Event subscription (fan-out):
- `endpoints` N:M `event_types` through `endpoint_event_types`.
- `event_types` 1:N `messages`.
- A message fans out to every endpoint of its application that subscribes to the message's event type.

## Communication

- Max 250 words per response, excluding code blocks.

## Web conventions

- Prettier: tabs, single quotes, no trailing commas, print width 100.
- `#lib` / `#lib/*` import aliases (package.json `imports`) map to `src/lib`.
- `adapter-auto` is a placeholder. Choose a real adapter when deployment is decided.

## UI / UX verification

Test every UI or UX change with Playwright driving the local `google-chrome-stable` (`channel: 'chrome'`). Do not download Playwright's bundled Chromium. Do not use the Claude in Chrome extension.

1. Check the ports first: `ss -ltn | rg ':8080|:5173'`. The user usually runs the API (`:8080`) and the web dev server (`:5173`) already. Use their servers. Start your own only if a port is free. Never stop a process by name (`pkill -x api`, `pkill -f cmd/api`): that also kills the user's servers. Stop only the PID you started. Restarting the API in dev mode truncates messages, deliveries, and attempts.
2. Write the test as a script in the scratchpad. Run it with `NODE_PATH=<repo>/web/node_modules bun <scratchpad>/<script>.ts`, so the import resolves to the web package's Playwright. Use a throwaway profile in the scratchpad.

   ```ts
   import { chromium } from 'playwright';

   const browser = await chromium.launchPersistentContext('<scratchpad>/chrome', {
   	channel: 'chrome',
   	headless: false,
   	slowMo: 250,
   	viewport: { width: 1280, height: 800 }
   });
   const page = browser.pages()[0] ?? (await browser.newPage());
   await page.goto('http://localhost:5173/<path>');
   await page.getByRole('button', { name: 'Send message…' }).click();
   await page.screenshot({ path: '<scratchpad>/shots/<name>.png' });
   await browser.close();
   ```

   - Run headed (`headless: false`) so the user can watch the process. Use headless only when the user asks or no display is available.
   - Drive real interactions: clicks, typing, dropdowns, Escape, focus order, copy buttons, create and delete flows.
   - Screenshot every changed page at desktop (`1280,800`) and mobile (`390,844`), then read the PNG files. Include the empty and error states (for example an unknown ID that returns 404).
   - Close the browser when the test is done and nothing is left half-way (no open dialog, no pending form, test rows cleaned up).
3. Test form actions with curl too. SvelteKit needs the `Origin` header:

   ```sh
   curl -s -w ' [%{http_code}]\n' -H 'Origin: http://localhost:5173' -H 'Accept: application/json' \
     -H 'Content-Type: application/x-www-form-urlencoded' \
     -X POST 'localhost:5173/<path>?/<action>' -d 'name=x'
   ```

   Prefer error cases that do not write data. Tell the user about any test rows you create.
4. Tell the user which interactions you did not check.
