# Seedbed

**Good ground for good software.**

Seedbed is a lightweight Go application scaffold by Spikenard. It provides the essential infrastructure for building, deploying and maintaining backend applications.

Configuration, SQLite, sqlc, migrations, HTTP infrastructure, Docker and CI — already in place, so you can focus on what you're building.

Seedbed is not a framework. It's a starting point.

Start small. Grow naturally.

**Built with intention.**

## Quick start

Requires Go 1.26 or newer and Make.

Copy `.env.example` to `.env` and set the required `ZIPH_API_KEY`. Set `ZIPH_WEBHOOK_SECRET` when receiving webhooks; it is optional at startup. Then run:

```sh copy Copy Setup Commands
make dev
```

The server listens on all interfaces at port 8080 by default; open
http://127.0.0.1:8080 locally. Set `PORT` in `.env` to change the port. The app
loads `.env` from the working directory without overriding existing environment
variables. A missing `.env` is allowed; other loading errors stop startup.
Air rebuilds and restarts on Go, SQL, and module-file changes. Restart `make dev`
after changing `.env`.

```sh copy Copy Example Requests
curl -i http://127.0.0.1:8080/health
curl -i http://127.0.0.1:8080/ready
```

## Configuration

| Variable | Default | Meaning |
| --- | --- | --- |
| `PORT` | `8080` | Listen port, 1–65535; binds to all interfaces |
| `DATABASE_PATH` | `./data/app.db` | Persistent SQLite file |
| `ZIPH_API_KEY` | required | Ziph API key for bot code |
| `ZIPH_WEBHOOK_SECRET` | empty | Optional at startup; required to accept signed webhooks |

## Development

| Command | Purpose |
| --- | --- |
| `make dev` | Run with automatic rebuild and restart |
| `make run` | Run without watching files |
| `make build` | Build `bin/app` with CGO disabled |
| `make generate` | Regenerate Go queries with pinned sqlc |
| `make check-generated` | Check generated-code drift |
| `make test` | Run HTTP and bot regression tests with a local fake provider |
| `make vet` | Run Go static checks |

Run `make generate` after changing query SQL. Air does not regenerate queries. Development tools run through `go run`; no global installations or Air config file are needed.

CI checks tests, formatting, vet, generated-code drift, and binary/container builds.

## Structure

```text
cmd/app/
  main.go                   Startup, wiring, HTTP settings, shutdown
  config.go                 Environment configuration
internal/app/
  http.go                   Chi routes, health/readiness, signed webhook validation
  bot.go                    Reply selection, composition, one direct SDK send
internal/database/          SQLite setup and embedded Goose migrations
  migrations/               Embedded Goose SQL migrations
  queries/                  Named SQL queries
  sqlc/                     Generated Go code
```

Application behavior shares one package. Startup supplies the concrete database,
Ziph client, signing secret, and logger through `app.NewHandler`; there are no
service, repository, or delivery layers above the SDK and generated queries.

## Database and migrations

Startup applies pending embedded Goose Up migrations before listening. Applied versions are skipped on restart; failures stop startup. The app never automatically rolls back migrations.

Add versioned SQL files with Goose Up/Down sections under `internal/database/migrations`. sqlc reads the same migrations as its schema source. Update queries, run `make generate`, and rebuild. Commit generated Go files; do not edit them by hand.

`GET /health` checks liveness. `GET /ready` pings the database with a two-second
timeout, returning 200 with `{"ready":true}` or 503 with `{"ready":false}`. It does
not inspect migration history or apply migrations. Goose handles migration
tracking and execution at startup; there is no additional schema-history audit.

SQLite uses WAL, foreign keys, a five-second busy timeout, and one pooled connection. Run one application instance with local persistent storage, not a shared network filesystem.

Stop the old instance and back up retained data before an upgrade. Never rewrite applied migrations. Use SQLite's backup API or a stopped-server backup that preserves WAL state; copying only a live `.db` file can lose data.

## Containers

Requires Docker with the Compose plugin.

```sh copy Copy Container Commands
docker compose up --build -d
docker compose logs -f app
docker compose down
```

The container runs as UID/GID 10001, stores SQLite under `/data`, and publishes port 8080 on loopback. Set `PORT` to change the host port. The named volume survives container replacement and `docker compose down`; **`docker compose down -v` deletes the data**.

## Start your own project

1. Copy the scaffold into a new repository.
2. Replace `github.com/spikenardco/seedbed` in `go.mod` and Go imports with your module path.
3. Rename the Compose project and image names in Compose and CI.
4. Add your application's schema, queries, and handlers.

The initial migration creates events and conversations. The bot reads event lists
and details directly through sqlc queries. No sample events are seeded; an empty
events table produces a no-events reply. Store `starts_at` as an RFC 3339 UTC
timestamp, such as `2026-12-05T18:00:00Z`, so event lists sort chronologically.
Prices are whole integer amounts; zero displays as Free. No currency is assumed.

This initial migration replaces the old notes scaffold and is intended for fresh
databases. A database that already applied the old migration 1 will not acquire
the new tables automatically. For retained data, use a separate upgrade migration;
do not reset the database or migration history. When renaming an existing Compose
deployment, retain or transfer its original data volume.

## Ziph webhooks

`POST /bot` receives Ziph webhooks, matching the original Mochawa demo.
The app requires `ZIPH_API_KEY`; `ZIPH_WEBHOOK_SECRET` is optional at
startup but required to accept webhooks. Compose forwards both variables. The
API key and webhook signing secret are separate credentials.

The handler limits requests to 1 MiB, verifies the raw body with the SDK, and
validates version-1 `message.received` events. Keep the host clock synchronized
for signature freshness checks. Messages without a sender phone are acknowledged
without a reply; opaque sender addresses are not treated as phone numbers.

The default response is the greeting menu. Browse Events reads the events table,
showing venue, capacity, and price. Longer lists show nine events and a Next
option to stay within WhatsApp's ten-option limit. Selecting an event loads its
current details from the database; deleted or invalid selections get an
unavailable reply. Help includes a Main Menu button. Tickets still falls back to
the greeting. There are no reservations, payments, or stored bot messages, and
the name prompt does not yet capture or persist a reply.

`internal/app/http.go` validates HTTP requests and calls the reply operation in
`internal/app/bot.go`, which queries events, composes a reply, then sends once
through the Ziph SDK.
Missing signing configuration returns 503; invalid signatures return 401;
malformed JSON, unsupported versions/event types, and blank event IDs return 400.
The incoming event ID is used as the SDK's required idempotency key; there is no
local deduplication, queue, or retry worker. Send failures return 502. No messages
are sent on startup or from a GET request.

Repeated delivery of an unchanged event reuses its reply key. This relies on the
provider's deduplication scope and retention, not a local exactly-once guarantee.
Changing a reply or catalogue between deliveries can change the payload under
the same key. Persist outgoing payloads if durable retries across deployments
become necessary; the current app does not do that.

Treat message contents as untrusted, and expose only the webhook path when using
a public tunnel.
