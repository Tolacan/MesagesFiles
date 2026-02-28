# AGENTS.md

## Cursor Cloud specific instructions

This is a Go backend API project for a clinical laboratory system (lab-api). It uses Clean Architecture with Go Fiber v2, PostgreSQL 16, and Redis 7.

### Services

| Service | How to start | Port |
|---------|-------------|------|
| PostgreSQL + Redis | `sudo docker compose up -d` | 5432, 6379 |
| Go API server | `go run cmd/server/main.go` | 8080 |

Docker must be running before starting the API server. Start Docker daemon with `sudo dockerd > /tmp/dockerd.log 2>&1 &` if not already running (requires fuse-overlayfs and iptables-legacy configured for the nested container environment).

### Development commands

See `Makefile` for standard commands: `make run`, `make build`, `make test`, `make lint`, `make docker-up`, `make docker-down`.

### Gotchas

- The CORS middleware panics if `AllowCredentials=true` with wildcard `AllowOrigins="*"`. In development mode (default), credentials are disabled when origins is `*`.
- The Go toolchain auto-upgraded to 1.24+ (required by `pgx/v5`). golangci-lint v1.64.8+ is needed to support this Go version.
- `.env` is loaded automatically by `godotenv` at startup. Default values are provided for all settings except external services (Twilio, Supabase) which are optional for local dev.
- Health check endpoint: `GET /api/v1/health` — verifies PostgreSQL and Redis connectivity.
