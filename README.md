# Ticketing

**Event registration and QR tickets over Ziph, built on Seedbed.**

Ticketing runs a Ziph conversation that lists events, collects an attendee name, saves a registration, and returns a QR ticket. It is built on [Seedbed](https://github.com/spikenardco/seedbed), the Go backend scaffold by Spikenard. Seedbed's `main` branch supplies the config, SQLite, sqlc, migrations, HTTP routing, Docker, and CI. This branch adds the events, registrations, and tickets code on top.

## Quick start

Requires Go 1.26 or newer and Make.

```sh
cp .env.example .env
# set ZIPH_API_KEY in .env
make dev
```

The server listens on all interfaces at port 8080. Check it locally:

```sh
curl -i http://127.0.0.1:8080/health
curl -i http://127.0.0.1:8080/ready
```

Set `PORT` to change the port. `.env` is read from the working directory and does not override variables already set; a missing file is fine, but a broken one stops startup. Air rebuilds on Go, SQL, and module-file changes. Restart `make dev` after editing `.env`.

## Configuration

| Variable | Default | Meaning |
| --- | --- | --- |
| `PORT` | `8080` | Listen port (1-65535) |
| `DATABASE_PATH` | `./data/app.db` | Persistent SQLite file |
| `ZIPH_API_KEY` | required | Ziph API key used to create the client |
| `ZIPH_WEBHOOK_SECRET` | empty | Optional at startup; `/bot` returns 503 without it |

## Development

| Command | Purpose |
| --- | --- |
| `make dev` | Run with automatic rebuild and restart |
| `make run` | Run without watching files |
| `make build` | Build `bin/app` with CGO disabled |
| `make generate` | Regenerate Go query code with pinned sqlc |
| `make gen-check` | Check generated-code drift |
| `make test` | Run tests |
| `make vet` | Run Go static checks |
| `make tidy` | Tidy `go.mod` and `go.sum` |
| `make clean` | Remove the `bin` build output |

Run `make generate` after changing SQL queries; Air does not regenerate them. The Makefile uses a locally installed `air` or `sqlc` when present and falls back to `go run`. CI runs tests, vet, the generated-code drift check, gofmt, a binary build, and a container build.

## Structure

```text
cmd/app/
  main.go                   Startup, wiring, HTTP settings, shutdown
  config.go                 Environment configuration
internal/app/
  http.go                   Routes, health/readiness, webhook handling
  bot.go                    Conversation flow and Ziph replies
internal/database/
  database.go               SQLite connection setup
  migrations.go             Embedded Goose migration runner
  migrations/               Embedded SQL migrations
  queries/                  Named SQL queries
  sqlc/                     Generated Go code
```

Startup passes the database, Ziph client, webhook secret, and logger to `app.NewHandler`. `internal/app` uses sqlc queries directly.

## Database and migrations

Startup applies embedded Goose `Up` migrations before listening. Applied versions are skipped and failures stop startup; there is no automatic rollback.

SQLite uses WAL, foreign keys, a five-second busy timeout, and one pooled connection. Run one instance against local storage, not a shared network filesystem.

Add versioned Goose migrations with `Up`/`Down` sections under `internal/database/migrations`; sqlc reads the same files as its schema. After changing queries, run `make generate` and commit the generated code. Do not edit it by hand.

`GET /health` is a liveness check. `GET /ready` pings the database with a two-second timeout and returns `200` with `{"ready":true}` or `503` with `{"ready":false}`. It does not check migration history.

Before upgrading, stop the instance and back up the data. Never rewrite applied migrations. Use SQLite's backup API or a stopped-server backup that preserves WAL state; copying a live `.db` file can lose data.

## Ziph webhook bot

`POST /bot` receives Ziph webhook payloads. `ZIPH_API_KEY` is required; if `ZIPH_WEBHOOK_SECRET` is unset, `/bot` returns 503.

The handler reads up to 1 MiB of JSON, parses a `ziph.MessageReceivedEvent`, and sends a reply through the Ziph SDK. Signature, event/version, and idempotency checks are not implemented; add them before exposing the endpoint publicly.

### Current flow

- Default: a View Menu with Browse Events, Tickets, and Help.
- Browse Events: lists up to 10 events; selecting one starts or refreshes a conversation for the sender and asks for the attendee name.
- Name reply: saves the name and asks the user to confirm or cancel.
- Confirm: saves a pending registration, marks it confirmed, clears the conversation, and replies with confirmation. No payment is taken and no place is reserved.
- Tickets: lists the sender's latest 10 registrations; selecting one shows ticket details and a QR code containing the registration ID.
- Help: explains the flow and offers a Main Menu action.

No deduplication, queue, or retry worker. Repeated deliveries can send repeated replies; each outgoing message uses a random idempotency key.

## Data model

The migrations create `events` (catalogue; `starts_at` is text, so use RFC 3339 UTC timestamps like `2026-12-05T18:00:00Z` to sort chronologically), `conversations` (per-phone in-progress state), `registrations`, and `tickets`.

Prices are whole integers; `0` displays as Free. No currency is assumed.

The bot reads and writes events, conversations, and registrations. The `tickets` table is scaffold only; the QR code encodes the registration ID, not a ticket row.

If you rename an existing Compose deployment, keep or move its data volume.

## Containers

Requires Docker with the Compose plugin.

```sh
docker compose up --build -d
docker compose logs -f app
docker compose down
```

The container runs as UID/GID 10001, stores SQLite under `/data`, and publishes port 8080 on loopback. Set `PORT` to change the host port. The named volume survives container replacement and `docker compose down`; `docker compose down -v` deletes the data. The runtime image has no shell, so use `docker compose logs` for debugging.

## Built on Seedbed

This branch is the ticketing application; `origin/main` is the Seedbed scaffold. When the scaffold changes, fetch it and rebase or merge this branch onto it. Keep the infrastructure files close to upstream, re-apply the ticketing changes in `internal/app` and `internal/database`, then run `make generate` and commit the result.

The module path, Compose project, and CI image still use the `seedbed` name. Rename them together if this stops being a downstream branch.
