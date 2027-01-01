# Momken Forge

Momken Forge is a modern, independent, metadata-driven application framework for business applications, built around a Go modular monolith and a Vue 3 + TypeScript RTL-first desk.

> Status: Phase 1 — core runtime foundation in progress. API, worker, and scheduler entry points plus configuration, health checks, request IDs, and baseline tests are being established.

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

The initial Go process entry points are `cmd/api`, `cmd/worker`, and `cmd/scheduler`. The API exposes `GET /health/live` and `GET /health/ready`; unknown routes return the standard JSON error envelope with a request ID. Configuration is read from `MOMKEN_ENV`, `MOMKEN_HTTP_ADDR` or `MOMKEN_HTTP_PORT`, and `MOMKEN_SHUTDOWN_TIMEOUT`.

Run baseline checks with `make test`, `make test-race`, `make vet`, and `make build`. CI runs these checks on feature-branch pushes and pull requests.

## Documentation

- [Product requirements](docs/product/requirements.md)
- [System architecture](docs/architecture/system-architecture.md)
- [Module boundaries](docs/architecture/module-boundaries.md)
- [Security and extensions](docs/architecture/security-and-extension-model.md)
- [Architecture decisions](docs/adr/README.md)
- [Implementation roadmap](docs/plan/implementation-roadmap.md)
- [Phase 0 checklist](docs/plan/phase-0.md)

## Contributing

Read [CONTRIBUTING.md](CONTRIBUTING.md). Architectural changes require an ADR. Planned features must not be described as implemented.

## License

GNU Affero General Public License v3.0. See [LICENSE](LICENSE).
