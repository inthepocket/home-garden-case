# ITP Home Garden API

Go API (Huma v2 + SQLite via `modernc.org/sqlite`), no Node/Nx tooling.

- `make run` - start the API (http://localhost:3000, docs at `/docs`)
- `make test` - run all tests (`go test ./...`)
- `make lint` - `go vet` and `gofmt` check
- `make build` - build `bin/api`

Layout: `cmd/api` entry point, `internal/{config,database,model,repository,service,middleware,api}`.
Chaos middleware (random 500s, random delay) is deliberate; disable it with `CHAOS_ERROR_RATE=0 CHAOS_MAX_DELAY_MS=0`.
