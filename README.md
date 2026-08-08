# Notification Preferences Service

Notification preferences management service — a single source of truth for deciding whether notifications can be sent to users. Takes into account personal settings, default values, and global policies.

## Stack

- **Go 1.25** + **Gin**
- **PostgreSQL 16** + **pgx/v5** (`database/sql` driver) + **sqlc** (typed queries)
- **golang-migrate** for schema migrations
- **Docker** + Docker Compose
- **testify** + **testcontainers-go** for tests
- **swaggo** for Swagger/OpenAPI docs

## Architecture

Vertical slice per domain — each package under `internal/` owns everything it needs (DTOs, errors, HTTP handler, service, repository, composition root). Packages under `internal/` cannot be imported from outside this module — enforced by the Go compiler.

```
main.go               entrypoint: env check, db connect, app.NewRouter, listen
internal/
├── domain/           shared types: NotificationType, Channel, Decision, EvaluationReason, validation
├── httpx/            HTTP infrastructure: auth, correlation id, logging, error responses, binding
├── db/               DB connection + generated sqlc client (db/sqlcgen)
├── health/           GET /health
├── preferences/      user preferences + quiet hours
├── policies/         global policies
├── evaluation/       priority-chain decision logic (depends on preferences + policies services)
├── app/              router assembly (used by main.go and e2e tests)
└── testutil/         testcontainers Postgres helper for integration/e2e tests
e2e/                   full HTTP-cycle tests (black-box, imports internal/app)
migrations/            golang-migrate SQL files
queries/               sqlc source queries
docs/                  generated Swagger spec (swag init)
```

Each domain package follows `dto.go` / `errors.go` / `handler.go` / `service.go` / `repository.go` / `wire.go`, with tests next to the code they cover (`service_test.go` — unit, fake repository; `repository_test.go` — integration, real Postgres via testcontainers).

## Running the project

### Requirements

- Docker and Docker Compose
- Go 1.25+, [sqlc](https://sqlc.dev), [golang-migrate](https://github.com/golang-migrate/migrate) (for local development / tests)

### Steps

```bash
# 1. Copy the config
cp .env.example .env

# 2. Start the app and the database
docker compose up --build -d
```

Migrations (including seeded default preferences) run automatically on container start.

> **PostgreSQL port:** `5433` (not the standard 5432 — usually taken by a local Postgres instance).
> `DATABASE_URL` in `.env` is already configured for this.

The service is available at:

- Swagger UI: http://localhost:3000/api
- Health check: http://localhost:3000/health

### Authentication

All endpoints (except `/health`) require the `x-api-key` header. The value comes from `API_KEY` in `.env`.

### Local development without Docker

```bash
go mod download
migrate -path migrations -database "$DATABASE_URL" up
go run .
```

After changing `queries/*.sql` or `migrations/*.sql`, regenerate the sqlc client:

```bash
sqlc generate
```

After changing Swagger annotations on handlers, regenerate docs:

```bash
swag init -g main.go --parseDependency --parseInternal
```

## Tests

```bash
# Unit tests only (no Docker required)
go test ./domain/... ./httpx/... ./evaluation/...

# All tests, including integration/e2e (require Docker for testcontainers)
go test ./...
```

Test layout:
- unit — service layer against a fake `repository` interface, no I/O
- integration — `repository_test.go` in each domain package, hits a real Postgres spun up via testcontainers + `migrate` CLI
- e2e — `e2e/app_test.go`, exercises the full HTTP stack (auth, validation, evaluate priority chain, CRUD) against the same router used by `main.go`

## API

| Method | Path | Description |
|--------|------|-------------|
| GET | `/health` | Health check (no API key required) |
| GET | `/users/:id/preferences` | Get preferences (defaults + overrides) |
| POST | `/users/:id/preferences` | Update a preference (upsert) |
| DELETE | `/users/:id/preferences/:type/:channel` | Reset to default |
| PUT | `/users/:id/quiet-hours` | Configure quiet hours |
| DELETE | `/users/:id/quiet-hours` | Remove quiet hours |
| POST | `/evaluate` | Check whether a notification can be sent |
| POST | `/policies` | Create/update a global policy |
| GET | `/policies` | List global policies (limit/offset) |

### Example `/evaluate` call

```bash
curl -X POST http://localhost:3000/evaluate \
  -H "Content-Type: application/json" \
  -H "x-api-key: secret" \
  -d '{
    "userId": "user-1",
    "notificationType": "marketing_email",
    "channel": "email",
    "region": "EU",
    "datetime": "2026-05-21T21:30:00Z"
  }'
```

```json
{
  "decision": "deny",
  "reason": "blocked_by_global_policy"
}
```

---

## Architecture and key decisions

### Priority chain in `/evaluate`

The decision is made by a sequential chain of rule checks (the first `deny` is the final answer):

1. **Global policy** — if `enabled=false` for the type/channel/region → `deny`
2. **Quiet hours** — if a marketing notification falls into the user's quiet window → `deny`
3. **Personal setting** — if the user explicitly disabled it → `deny`
4. **Default** — if the default is disabled → `deny`
5. → `allow`

### Lazy user initialization

Records for users are not created upfront. `GET /users/:id/preferences` returns defaults for unknown users. Overrides are only persisted when settings are explicitly changed.

### Idempotency

All write operations use `INSERT ... ON CONFLICT DO UPDATE` (upsert). A repeated call with the same parameters produces the same result with no side effects.

### Observability

- Every HTTP request is logged with method, path, status, and response time
- Every request gets an `x-correlation-id` (taken from the header or generated) and it's propagated through `context.Context` into all logs
- All errors return `correlationId` in the response body for easier debugging

### Migrations

Migrations are split by domain, applied via `golang-migrate`:
- `000001` — enum types, default preferences (seeded)
- `000002` — personal user settings
- `000003` — quiet hours
- `000004` — global policies

---

## What to add for production

- **JWT authentication** — instead of a single API key, with user context in the token
- **Redis cache** — for default preferences (rarely change, read on every `/evaluate`)
- **Metrics** — Prometheus counters for `allow`/`deny` decisions broken down by type/channel/reason
- **Outbox pattern** — publishing settings-change events for downstream consumers
- **Audit log** — history of who changed what and when
- **Region validation** — enum instead of a free-form string
- **Rate limiting** — protect `/evaluate` from abuse
- **Graceful shutdown** — wait for active requests to finish before stopping
