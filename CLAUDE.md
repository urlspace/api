# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project Overview

Go HTTP API server (`github.com/urlspace/api`) using Go 1.27.0, the standard library's `net/http` package, PostgreSQL via `pgx`, and OpenTelemetry for tracing.

## Development Philosophy

**Prefer standard library**: Always use Go's standard library over third-party dependencies unless explicitly stated otherwise.

## Development Commands

```bash
make dev              # Live reload via air
make build port=8080 db_url=... resend_api_key=...  # Build binary
make run              # Build and run
make test             # Run tests
make test-coverage    # Tests with coverage
make gen              # Regenerate sqlc code
make install-tools    # Install air, sqlc, migrate
make migrate-create name=<name>     # Create new migration
make migrate-up db_url=<url>        # Run migrations up
make migrate-down db_url=<url>      # Run migrations down
make docker-up / docker-down        # Docker Compose
```

Run a single test:

```bash
go test ./internal/user/ -run TestValidateUsername
```

## Environment Variables

| Variable                         | Required | Description                                   |
| -------------------------------- | -------- | --------------------------------------------- |
| `ADMIN_EMAIL`                    | Yes      | Admin email address                           |
| `DASHBOARD_URL`                  | Yes      | Dashboard origin (CORS)                       |
| `DATABASE_URL`                   | Yes      | PostgreSQL connection string                  |
| `OTEL_EXPORTER_OTLP_COMPRESSION` | No       | OTLP exporter compression (e.g., `gzip`)      |
| `OTEL_EXPORTER_OTLP_ENDPOINT`    | No       | OTLP exporter endpoint URL                    |
| `OTEL_EXPORTER_OTLP_HEADERS`     | No       | Headers for OTLP exporter (e.g., auth tokens) |
| `OTEL_RESOURCE_ATTRIBUTES`       | No       | Additional OTEL resource attributes           |
| `OTEL_SERVICE_NAME`              | No       | OpenTelemetry service name                    |
| `POLAR_ACCESS_TOKEN`             | Yes      | Polar organization access token               |
| `POLAR_API_URL`                  | Yes      | Polar API base URL (sandbox or production)    |
| `POLAR_PRODUCT_IDS`              | Yes      | Comma-separated Polar Unlimited product IDs   |
| `POLAR_WEBHOOK_SECRET`           | Yes      | Polar webhook signing secret (`whsec_...`)    |
| `PORT`                           | Yes      | Port the server listens on                    |
| `RESEND_API_KEY`                 | Yes      | Resend API key for sending emails             |
| `SITE_URL`                       | Yes      | Website origin (CORS, email links)            |

## Architecture

The codebase follows a **domain-driven layout** with domain packages (`user`, `link`, `tag`, `collection`), each defining their own models, repository interfaces, validation, services, and error types. The `uow` (unit of work) package coordinates cross-domain operations.

### Key layers

- **`cmd/api/main.go`** — Entry point. Wires config, database, repositories, services, tracing, and server. Handles graceful shutdown.
- **`cmd/cron/main.go`** — Scheduled maintenance binary (Railway cron service, `Dockerfile.cron`). Needs only `DATABASE_URL`; calls repositories directly, runs once and exits. No OpenTelemetry.
- **`internal/user/`** — User domain: `User`, `Session`, and `Token` models, `Repository`, `SessionRepository`, and `TokenRepository` interfaces, `Service` (business logic for auth flows, CRUD, API token management), validation functions, and sentinel errors.
- **`internal/link/`** — Link domain: `Link` model, `Repository` interface, validation, and sentinel errors.
- **`internal/tag/`** — Tag domain: `Tag` model, `Repository` interface, `Service`, validation, and sentinel errors.
- **`internal/collection/`** — Collection domain: `Collection` model, `Repository` interface, `Service`, validation, and sentinel errors.
- **`internal/uow/`** — Unit of work: coordinates link + tag + collection operations within transactions. Defines `EnrichedLink` (link with tags and collection info).
- **`internal/postgres/`** — PostgreSQL implementations of repository interfaces. `Connect()` sets up the connection pool. One file per repository (`repository_users.go`, `repository_sessions.go`, `repository_tokens.go`, `repository_links.go`, `repository_tags.go`, `repository_collections.go`).
- **`internal/server/`** — HTTP layer: route registration (`server.go`), all handlers (`handler_*.go`), all middlewares (`middleware_*.go`), JSON response helpers and response DTOs (`helpers.go`).
- **`internal/db/`** — sqlc-generated code. Do not edit manually; regenerate with `make gen`.
- **`internal/config/`** — `LoadConfig()` reads env vars. Shared constants: session durations, context keys.
- **`internal/emails/`** — `EmailSender` interface + Resend implementation. Template rendering for transactional emails.

### Data flow

```
HTTP request → middleware stack → handler → domain Service → Repository interface → postgres implementation → sqlc/db
```

### Routing

All routes are registered with the full `/v1/` path on a single `http.ServeMux` in `internal/server/server.go`, with method prefixes (e.g., `GET /v1/links/{id}`). No `http.StripPrefix`: nesting muxes hides the matched pattern from OTel instrumentation, so spans and the `http_route` metric label would all read `/v1/`.

Middleware composition:

- **Global**: `loggingMiddleware` → `commonHeadersMiddleware` → `maxBodySizeMiddleware`
- **Session-only routes**: wrapped with `sessionOnly(handler)` — cookie auth only (token management, signout)
- **Session or token routes**: wrapped with `sessionOrToken(handler)` — cookie or Bearer token (links, tags, collections, me)
- **Admin routes**: wrapped with `adminOnly(handler)` (which is `middlewareStack(sessionOrToken, admin)`)

### Validation pattern

Each domain package contains its own validation functions (e.g., `user/validation.go`, `link/validation.go`, `collection/validation.go`). Validators are called by the service layer before any repository calls. They return sanitized values alongside errors.

### Error mapping

Each domain package has a `map_error_to_http.go` file that maps domain sentinel errors to HTTP status codes. Handlers use these to translate service errors into appropriate JSON error responses.

### Response format

All JSON responses: `{"status": "ok"|"error", "data": ...}`

### Authentication

Two auth methods, configured per-route via `AuthConfig{UseSession, UseToken}`:

- **Sessions** — random token stored in `session` cookie (hashed in DB). Have a 30-day sliding expiry (renewed when < 15 days remaining). Used for browser-based access.
- **API Tokens** — Format `yp_<random>`, sent via `Authorization: Bearer <token>` header. No expiry. Stored as SHA-256 hash. Used for programmatic access.

Cookie is checked first. On success, user ID is stored in request context via `config.UserIDContextKey`. Token management endpoints require session auth only.

## Key Dependencies

| Package                          | Purpose                        |
| -------------------------------- | ------------------------------ |
| `github.com/jackc/pgx/v5`        | PostgreSQL driver              |
| `github.com/google/uuid`         | UUID types                     |
| `github.com/resend/resend-go/v3` | Transactional email via Resend |
| `golang.org/x/crypto`            | Password hashing (argon2id)    |
| `go.opentelemetry.io/otel`       | OpenTelemetry tracing          |

## SQL & Migrations

- Migrations live in `sql/migrations/` (sequential numbered, `.up.sql`/`.down.sql`)
- Queries live in `sql/queries/` (one file per domain: `links.sql`, `tags.sql`, `collections.sql`, `sessions.sql`, `tokens.sql`, `users.sql`)
- sqlc config: `sqlc.yml` — generates to `internal/db/` with `emit_interface: true` and `emit_empty_slices: true`
