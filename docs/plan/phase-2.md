# Phase 2 — Identity and Security

**Status:** In progress. Identity primitives and a PostgreSQL-backed HTTP authentication slice are implemented. Phase 2 is not accepted as production-ready.

## Implemented

- Argon2id password hashing with random salts and bounded verification parameters.
- Normalized email lookup and generic invalid-credential responses.
- Opaque random session and CSRF tokens; only SHA-256 token digests are persisted.
- Session expiry, logout revocation, and self-service password change with rotation of all active sessions.
- PostgreSQL connection pool with explicit limits, readiness ping, embedded transactional migrations, and migration ledger.
- Persistent users, roles, permissions, user-role assignments, sessions, and audit events.
- PostgreSQL repositories for user lookup/provisioning, sessions, and audit writes.
- Atomic login/session/audit and password-update/session-rotation/audit transactions.
- Append-only audit-event trigger and non-empty action constraint.
- HTTP login, current-session, logout, and password-change endpoints.
- HttpOnly session cookie, readable SameSite CSRF cookie, and double-submit CSRF validation bound to the server-side session digest.
- Per-IP-and-normalized-email login throttling with bounded in-memory buckets and Retry-After responses. RemoteAddr is used; forwarded headers are not trusted.
- Strict JSON decoding, 1 MiB request limit, no-store auth responses, and baseline API security headers.
- PostgreSQL integration tests for migration idempotency, user/role reads, session create/revoke, atomic login/audit rollback, audit immutability, and atomic password rotation.
- CI includes PostgreSQL 17 integration tests, race detector, vet, and builds.

## HTTP endpoints

- `POST /api/v1/auth/login`
- `GET /api/v1/auth/session`
- `POST /api/v1/auth/logout`
- `POST /api/v1/auth/password`

Set `MOMKEN_DATABASE_URL` to enable database-backed authentication. Production configuration requires it. Apply migrations explicitly with `go run ./cmd/migrate`; the API does not silently migrate the database on startup.

## Remaining before Phase 2 acceptance

- Password reset/recovery and administrative session revocation.
- Role/permission administration and permission catalog enforcement across all modules.
- Distributed/persistent login throttling for multi-process deployments; current limiter is process-local.
- CSRF Origin validation and full deployment cross-origin policy.
- PostgreSQL-backed IDOR, privilege-escalation, disabled-account, and object-level authorization integration tests.
- Database privilege separation and audit retention/export policy.
- Security review of password policy, cookie domain/path, TLS/proxy assumptions, and secret handling.

No administrator account is seeded by migration. Bootstrap/provisioning policy remains an explicit decision before the first production installation.
