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
