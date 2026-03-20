# Dobby Connect API

Dobby Connect is the backend service that powers the modern Dobby Connect experience. This repository started from the PDPO core architecture but has been pared back and rebranded so that you can build Dobby-specific workflows (from applications to registries) without carrying the full legacy implementation.

## Getting started

### Prerequisites

* Go 1.24.2 or newer (Go 1.25 is the tested target)
* Docker (optional, required for the composed services)
* Make

### Clone and configure

```bash
git clone https://github.com/BindyaPhilip/dobby-connect.git
cd dobby-connect
cp env.example .env
cp config.yaml.example config.yaml
```

Fill `.env` with your ports/credentials and update `config.yaml` for your storage/migrations. The defaults in `config.yaml.example` are safe for a local PostgreSQL instance listening on `127.0.0.1:5432`.

### Install dependencies

```
make packages
```

### Run locally

```
make run
```

`make run` sources `.env`. Use `make start` to force `PRETTY_LOG_PRINT=true` for more readable logs during local development.

### Docker compose

Build and run the API inside a container with:

```
docker-compose up --build
```

The compose file now builds the local binary and exposes `APP_HTTP_PORT` (default `26601`). Update the port and `DB` settings inside `.env` before running in another environment.

### Swagger / API docs

The service hosts static Swagger UI on `/swagger`. The spec lives in `./docs/swagger.json` (and `swagger.yaml` for tooling). Update that file if you add new handlers and rerun `make doc` once real swagger annotations exist.

## Project structure

* `cmd/`: entry point wiring the server, logger, and goose migrations.
* `api/`: HTTP handler wiring, middleware, and routing helpers.
* `config/`: YAML loader and default settings for server, storage, and logging.
* `pkg/`: shared utilities (validators, encoders, logger adapters, HTTP clients, and helpers).
* `docs/`: the static Swagger/OpenAPI spec that backs `/swagger`.
* `internal/store/sql`: migration/queries scaffolding (currently empty, ready for your sqlc/goose files).

## Database migrations

Migrations live under `internal/store/sql/migrations`. Use the Makefile helpers:

* `make migrate-up`
* `make migrate-down`
* `make migrate-reset`

`runMigration` in `cmd/main.go` will call `goose` whenever there are `.sql` files present, so add your scripts and keep the directories under version control.

## Config & environment variables

The app reads `config.yaml` for defaults and `.env` for runtime overrides. Key values:

* `APP_HTTP_PORT`: how the HTTP server binds.
* `LOGGING.enabled` + `logging.file`: date-stamped logs go to the configured file.
* `STORAGE.dsn`: PostgreSQL connection string.
* `APP.credentials`: placeholder username/password (used for future auth layers).

The example env file (`env.example`) already documents database, port, and logger variables for local development—customize them per environment.

## Testing

```
make test
```

This runs `go test ./...`.

## Next steps

1. Flesh out `api/http/handlers` with real endpoints and wire them into `handlers.NewHandler`.
2. Populate `internal/store/sql/{migrations,queries}` and run `sqlc` if you need typed database access.
3. Keep `docs/swagger.json` in sync with new routes so `/swagger` stays accurate.
4. Update `docker-compose.yaml` to include other supporting services (auth, notifier, etc.) if the product requires them later.

## CI / Deployment

The `.github/workflows` scripts now run Go tests on `develop` and `main` branches. Adjust the workflows as your release process matures.
