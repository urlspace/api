# url.space - API

Everything backend related behind the url.space.

## Local development

Prerequisites:

- Go 1.27+
- Docker
- cloudflared

1. `cp .env.example .env` and fill in the values
2. `make install-tools`
3. `make docker-up`
4. `make migrate-up db_url=postgres://postgres:postgres@localhost:5432/urlspace?sslmode=disable`
5. `make dev`

## Commands

- `make dev` — run the API with live reload
- `make test` — run tests
- `make gen` — regenerate sqlc code after SQL changes
- `make migrate-create name=<name>` — create a new migration
- `make migrate-up db_url=<url>` — apply migrations
- `make build` — build the production binary
- `make tunnel-start` — expose the Polar webhook endpoint via Cloudflare Tunnel
- `make tunnel-stop` — stop the Cloudflare Tunnel
- `make tunnel-info` — show Cloudflare Tunnel status and connections

## License

Fair source under [FSL-1.1-ALv2](LICENSE.md). Each release becomes Apache-2.0 after two years.
