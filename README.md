# expense-api

Go backend for an expense management SaaS — learning project built feature by feature.

**Current progress:** Phase 0 (foundation) + Phase 1 (user registration)

## Stack

- Go 1.26 · chi · pgx · PostgreSQL · Docker Compose · bcrypt

## Prerequisites

- [Go](https://go.dev/dl/)
- [Docker Desktop](https://www.docker.com/products/docker-desktop/)
- [golang-migrate](https://github.com/golang-migrate/migrate) (`brew install golang-migrate`)

## Quick start

```bash
# Start Postgres
docker compose up -d

# Apply migrations
migrate -path db/migrations \
  -database "postgres://expense:expense@localhost:5432/expense?sslmode=disable" \
  up

# Run API
go run ./cmd/api
```

## Endpoints

| Method | Path | Description |
|---|---|---|
| GET | `/health` | Health check |
| POST | `/api/v1/auth/register` | Register user (`email`, `password`) |

### Register example

```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{"email":"you@example.com","password":"yourpassword123"}'
```

## Project layout

```text
cmd/api/              HTTP server entrypoint
internal/config/      Environment configuration
internal/handler/     HTTP handlers
internal/service/     Business logic
internal/repository/  Database access
db/migrations/        SQL migrations
```

## Environment variables

| Variable | Default |
|---|---|
| `PORT` | `8080` |
| `DATABASE_URL` | `postgres://expense:expense@localhost:5432/expense?sslmode=disable` |
| `LOG_LEVEL` | `info` |

## License

Private learning project.
