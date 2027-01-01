# Phase 1 — Core Runtime

<badge>Complete — verified on feature branch</badge>

**Verified commit:** `ce49ba577c9b3315186930bdf8d9190cde5308c8`  
**GitHub Actions:** [Go CI run #19](https://github.com/dawoodalbarakani/momken-forge/actions/runs/53166805974) — success.  
**Pull request:** [#1](https://github.com/dawoodalbarakani/momken-forge/pull/1) — open, not merged.

## Scope

Establish the smallest reliable Go runtime foundation before implementing identity, metadata, or business modules.

## Implemented in this branch

- Go 1.25.0 module baseline.
- Separate API, worker, and scheduler process entry points.
- Environment configuration with validation for runtime environment, HTTP address/port, and shutdown timeout.
- JSON structured logging through the standard library.
- HTTP request IDs, preserving a bounded caller-supplied ID or generating a random ID.
- Liveness and readiness endpoints, with injectable dependency checks.
- Stable JSON error envelope for unknown routes, including machine-readable code, safe message, and request ID.
- Strict HTTP listen-address and port validation (including IPv6 host syntax).
- HTTP server read-header and idle timeouts, plus signal-driven graceful shutdown.
- Worker and scheduler cancellation on SIGINT/SIGTERM.
- Unit tests for configuration validation, defaults, health behavior, request IDs, and worker/scheduler cancellation.
- API integration test proving graceful shutdown waits for an in-flight request to finish.
- CI gates for unit tests, race detection, go vet, and process builds.

## Configuration

| Variable | Default | Description |
| --- | --- | --- |
| `MOMKEN_ENV` | `development` | `development`, `test`, `staging`, or `production` |
| `MOMKEN_HTTP_ADDR` | `:8080` | API listen address |
| `MOMKEN_HTTP_PORT` | unset | Optional port override from 1 to 65535 |
| `MOMKEN_SHUTDOWN_TIMEOUT` | `10s` | Positive Go duration for graceful shutdown |

## Local verification

```sh
make test
make test-race
make vet
make build
```

## Deliberate limitations

- Worker and scheduler are lifecycle shells; job transport and scheduling behavior belong to Phase 7.
- Readiness checks are injectable but no PostgreSQL or Redis adapters are wired yet.
- Authentication, authorization, persistence, and application routes are not implemented.
- Readiness dependency adapters remain unwired until PostgreSQL and Redis are introduced.
- No production deployment is included.

## Exit criteria

Phase 1 is complete only when the full CI workflow passes on the final branch head and lifecycle behavior has adequate automated coverage. Do not infer completion from source creation alone.
