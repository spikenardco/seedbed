# Seedbed

Good ground for good software.

Seedbed is a lightweight Go backend scaffold by Spikenard. It provides the essential infrastructure for building, deploying and maintaining backend applications.

Configuration, SQLite, sqlc, migrations, HTTP Infrastructure, Makefile, Docker, and CI are already set up, so you can start on your own code.

Seedbed is not a framework. It's a starting point.

Start small. Grow naturally.

## Quick start

You need Go 1.26 or newer and Make.

```sh
cp .env.example .env
# set ZIPH_API_KEY in .env
make dev
```

The app listens on port 8080. Check that it's up:

```sh
curl -i http://127.0.0.1:8080/health
curl -i http://127.0.0.1:8080/ready
```

The server binds to all interfaces on port 8080 by default. Set `PORT` in `.env` to change it. The app reads `.env` from the working directory and does not override variables already set in your environment. A missing `.env` is fine; a broken one stops startup. Air rebuilds and restarts when Go, SQL, or module files change. Restart `make dev` after editing `.env`.

## Configuration

| Variable | Default | Meaning |
| --- | --- | --- |
| `PORT` | `8080` | Listen port (1-65535) |
| `DATABASE_PATH` | `./data/app.db` | Persistent SQLite file |
| `ZIPH_API_KEY` | required | API key for the bundled Ziph example |
| `ZIPH_WEBHOOK_SECRET` | empty | Optional at startup; required for the webhook route |

## Development

| Command | Purpose |
| --- | --- |
| `make dev` | Run with rebuild on file changes |
| `make run` | Run without watching files |
| `make build` | Build `bin/app` with CGO disabled |
| `make generate` | Regenerate sqlc Go code |
| `make gen-check` | Check for generated-code drift |
| `make test` | Run the test suite |
| `make vet` | Run `go vet` |
| `make tidy` | Tidy `go.mod` and `go.sum` |
| `make clean` | Remove the `bin` build output |

Run `make generate` after changing query SQL. Air won't regenerate queries for you. Tools run through `go run` when they aren't installed, so you don't need global installs or an Air config file.

CI runs tests, gofmt, vet, the generated-code drift check, a binary build, and a container build.

## Structure

```text
cmd/app/
  main.go       Startup, wiring, HTTP settings, shutdown
  config.go     Environment configuration
internal/app/
  http.go       Routes, health and readiness, webhook handling
  bot.go        Example Ziph reply handler
internal/database/
  migrations/   Embedded Goose migrations
  queries/      Named SQL queries
  sqlc/         Generated Go code
```

Startup passes the database, Ziph client, signing secret, and logger into `app.NewHandler`. There are no service or repository layers above the SDK and generated queries.

## Database and migrations

Startup applies pending embedded Goose Up migrations before it listens. Applied versions are skipped on restart, and a failed migration stops startup. The app never rolls back automatically.

Add versioned SQL files with Goose Up and Down sections under `internal/database/migrations`. sqlc uses the same migrations as its schema source. Change your queries, run `make generate`, and rebuild. Commit the generated Go files and don't edit them by hand.

`GET /health` is a liveness check. `GET /ready` pings the database with a two-second timeout and returns 200 with `{"ready":true}` or 503 with `{"ready":false}`. Goose handles migration tracking at startup; `/ready` does not inspect migration history.

SQLite runs in WAL mode with foreign keys on, a five-second busy timeout, and one pooled connection. Run one instance with local storage, not a shared network filesystem.

Before an upgrade, stop the old instance and back up the data. Never rewrite an applied migration. Use SQLite's backup API or a backup from a stopped server that keeps WAL state; copying a live `.db` file can lose data.

## Containers

You need Docker with the Compose plugin.

```sh
docker compose up --build -d
docker compose logs -f app
docker compose down
```

The container runs as UID/GID 10001, stores SQLite under `/data`, and publishes port 8080 on loopback. Set `PORT` to change the host port. The named volume survives container replacement and `docker compose down`. `docker compose down -v` deletes the data.

The runtime image is `scratch`: it holds the binary and CA certificates, with no shell. Use `docker compose logs` rather than `docker compose exec` when debugging.

## Start your own project

1. Copy the scaffold into a new repository.
2. Replace `github.com/spikenardco/seedbed` in `go.mod` and Go imports with your module path.
3. Rename the Compose project and image names in Compose and CI.
4. Replace the example handler and add your schema, queries, and handlers.
