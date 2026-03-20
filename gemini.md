# Dobby Connect API

## Getting Started

1. Clone the repository and set up configs:

```bash
git clone https://github.com/BindyaPhilip/dobby-connect.git
cd dobby-connect
cp env.example .env
cp config.yaml.example config.yaml
```

2. Install Go dependencies: `make packages`

3. Run the API: `make run`

The server listens on `APP_HTTP_PORT` (default `26601`). Adjust `.env` and `config.yaml` for your database and logging setup before going further.

## Swagger

Visit `/swagger` for the embedded Swagger UI. The spec lives in `docs/swagger.json`/`yaml` and should be updated when you add new handlers.

## Project layout

* `cmd/`: entrypoint with logger + migration wiring.
* `api/`: HTTP handler/router/middleware helpers.
* `config/`: YAML loader and defaults.
* `pkg/`: reusable utilities for HTTP encoding, logging, and helpers.
* `docs/`: the static OpenAPI spec powering `/swagger`.
* `internal/store/sql`: migrations/queries (ready for goose/sqlc).

## Database & migrations

Scripts belong in `internal/store/sql/migrations`. Use the Makefile helpers when migrations exist (`make migrate-up`, `make migrate-down`, `make migration name=...`).
