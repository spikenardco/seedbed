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
set -a
. ./.env
set +a
make dev
```

The server listens at http://127.0.0.1:8080. Air rebuilds and restarts it on Go, SQL, and module-file changes. Configuration comes from exported environment variables; the app does not load `.env` itself.

```sh copy Copy Example Requests
curl -i http://127.0.0.1:8080/health
curl -i http://127.0.0.1:8080/ready
curl -i http://127.0.0.1:8080/notes \
  -H 'Content-Type: application/json' -d '{"body":"First note"}'
curl -i http://127.0.0.1:8080/notes/1
```

The notes routes are an unauthenticated example. Keep them local until you replace or secure them.

## Configuration

| Variable | Default | Meaning |
| --- | --- | --- |
| `HTTP_ADDR` | `127.0.0.1:8080` | Listen host and port |
| `DATABASE_PATH` | `./data/app.db` | Persistent SQLite file |
| `LOG_LEVEL` | `info` | slog level: debug, info, warn, error |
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
| `make vet` | Run Go static checks |

Run `make generate` after changing query SQL. Air does not regenerate queries. Development tools run through `go run`; no global installations or Air config file are needed.

CI checks formatting, vet, generated-code drift, and binary/container builds. No test suite is included.

## Structure

```text
cmd/app/                    Startup and shutdown
internal/config/            Environment configuration
internal/database/          SQLite and migration readiness
  migrations/               Embedded Goose SQL migrations
  queries/                  Named SQL queries
  sqlc/                     Generated Go code
internal/server/            Chi routes, notes example, Ziph webhook
```

## Database and migrations

Startup applies pending embedded Goose Up migrations before listening. Applied versions are skipped on restart; failures stop startup. The app never automatically rolls back migrations.

Add versioned SQL files with Goose Up/Down sections under `internal/database/migrations`. sqlc reads the same migrations as its schema source. Update queries, run `make generate`, and rebuild. Commit generated Go files; do not edit them by hand.

`GET /health` checks liveness. `GET /ready` checks database access and migration history without applying migrations.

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
4. Replace the notes example with your own schema, queries, and handlers.

Before initializing your first persistent database, remove `internal/server/notes.go` and its `notesRoutes` registration, replace the notes migration and queries, and run `make generate`.

If the example migration has already been applied to retained data, preserve its history and add a new migration instead. When renaming an existing Compose deployment, retain or transfer its original data volume.

## Ziph webhooks

`POST /webhooks/ziph` is always registered. The app requires `ZIPH_API_KEY`; `ZIPH_WEBHOOK_SECRET` is optional at startup. Without a signing secret, webhook requests are rejected. Compose forwards both variables. The API key and webhook signing secret are separate credentials.

The handler limits requests to 1 MiB, verifies the raw body with the SDK, validates version-1 `message.received` events, and returns 204. It sends no replies and stores no messages. Keep the host clock synchronized for signature freshness checks.

Add bot behavior in `internal/server/ziph.go`. Persist and deduplicate event IDs before introducing business effects. Treat message contents as untrusted, and expose only the webhook path when using a public tunnel.
