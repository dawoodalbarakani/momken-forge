# Momken Forge

Momken Forge is an independent metadata-driven business application framework built around a Go modular monolith and a Vue 3 + TypeScript RTL-first desk.

> Status: Phase 2 — identity and security foundations in progress.

## Approved decisions

- Backend: Go; architecture: modular monolith.
- Frontend: Vue 3 + TypeScript + Vite.
- UI: Arabic RTL-first, architected for English LTR.
- Data: PostgreSQL; Redis for cache and background-job transport.
- Deployment: one independent installation per organization; no shared multi-tenant SaaS in v1.
- Extensions: trusted Go server extensions and TypeScript/Vue browser extensions.
- No Frappe or ERPNext runtime/API/data compatibility requirement.
- License: AGPL-3.0.

## Runtime

Processes: `cmd/api`, `cmd/worker`, `cmd/scheduler`, and `cmd/migrate`. The API exposes health endpoints and login/session/logout routes. Configure `MOMKEN_ENV`, `MOMKEN_HTTP_ADDR` or `MOMKEN_HTTP_PORT`, `MOMKEN_DATABASE_URL`, and `MOMKEN_SHUTDOWN_TIMEOUT`.

Apply migrations explicitly with `go run ./cmd/migrate`, then run `go run ./cmd/api`. Production requires `MOMKEN_DATABASE_URL`.

## Authentication

- `POST /api/v1/auth/login`
- `GET /api/v1/auth/session`
- `POST /api/v1/auth/logout`

The session cookie is HttpOnly. The CSRF cookie is browser-readable and must be echoed in `X-CSRF-Token` for logout. Never expose the session token to JavaScript.

Run `make test`, `make test-race`, `make vet`, and `make build`. CI runs integration tests against PostgreSQL 17.

## Documentation

- [Requirements](docs/product/requirements.md)
- [Architecture](docs/architecture/system-architecture.md)
- [Security](docs/architecture/security-and-extension-model.md)
- [ADRs](docs/adr/README.md)
- [Roadmap](docs/plan/implementation-roadmap.md)
- [Phase 2 report](docs/plan/phase-2.md)

## License

GNU Affero General Public License v3.0. See [LICENSE](LICENSE).
