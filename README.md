# ITP Home Garden API

A Go API for a home-garden case: CRUD for users, gardens and plants. It is built with [Huma](https://huma.rocks/) and SQLite (pure-Go `modernc.org/sqlite`, no CGO).

## Prerequisites

- [Go](https://go.dev/dl/) 1.24 or newer

## Run the backend

```sh
make run
# or
go run ./cmd/api
```

Once it is running, the API docs are at http://localhost:3000/docs (OpenAPI spec at http://localhost:3000/openapi.json or http://localhost:3000/openapi.yaml; OpenAPI 3.0 variants at `/openapi-3.0.json` and `/openapi-3.0.yaml`).

Other commands: `make test`, `make lint`, `make build`.

## Configuration

Environment variables:

| Variable | Default | Description |
| --- | --- | --- |
| `HOST` | `localhost` | Listen host |
| `PORT` | `3000` | Listen port |
| `DB_PATH` | `db.sqlite` | SQLite database file |
| `CHAOS_ERROR_RATE` | `10` | Percentage (0-100) of requests that fail with a random 500. `0` disables |
| `CHAOS_MIN_DELAY_MS` | `200` | Minimum artificial response delay in ms |
| `CHAOS_MAX_DELAY_MS` | `2000` | Maximum artificial response delay in ms. `0` disables the delay |

The chaos behaviour is deliberate, to test error handling and retry logic in a client. Docs routes (`/docs`, `/openapi*`, `/schemas`) are never affected. To turn it off:

```sh
CHAOS_ERROR_RATE=0 CHAOS_MAX_DELAY_MS=0 make run
```

## Docker

Build a minimal image (static binary on `scratch`) and run it:

```sh
docker build -t home-garden-api .
docker run --rm -p 3000:3000 -v garden-data:/data home-garden-api
```

### Export the image as a tarball

```sh
docker save home-garden-api | gzip > home-garden-api.tar.gz
```

Load it on another machine and run it:

```sh
docker load < home-garden-api.tar.gz
docker run --rm -p 3000:3000 home-garden-api
```

If the target machine has a different CPU architecture, build with `docker build --platform linux/amd64 -t home-garden-api .` (or `linux/arm64`) first.

## How to add your frontend

The repository is a plain Go module now, so there is no monorepo tooling for frontends. Either create a separate repository for your frontend, or add it in a `web/` folder in this repository with its own tooling (for example `npm create vite@latest web`). Use the OpenAPI spec at `/openapi.json` to generate a typed client. The [Bruno](https://www.usebruno.com/) collection in `bruno/` can be used to try out the API.
