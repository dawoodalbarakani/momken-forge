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
- Protected security administration endpoints for role catalog, permission catalog, role grants, and audited role-permission replacement. Read routes require `permissions.read`; mutation requires `permissions.manage`, same-origin validation, and session-bound CSRF. The built-in administrator role cannot be edited through this API, and `permissions.manage` cannot be delegated.
- HttpOnly session cookie, readable SameSite CSRF cookie, and double-submit CSRF validation bound to the server-side session digest.
- Versioned baseline permission catalog with least-privilege grants for administrator, builder, and business_user roles. The migration grants capabilities to the administrator role but never creates an administrator account or credentials.
- Per-IP-and-normalized-email login throttling with bounded in-memory buckets and Retry-After responses. RemoteAddr is used; forwarded headers are not trusted. This remains process-local and is not suitable as the final multi-process control.
- Strict JSON decoding, 1 MiB request limit, no-store auth responses, and baseline API security headers.
- Same-origin validation for browser state-changing authentication requests; originless non-browser clients continue to rely on the independent CSRF double-submit check.
- HTTP authentication middleware resolves opaque sessions and current user roles from server-side storage, rejects revoked/expired sessions and disabled users, and fails closed on infrastructure errors.
- API runtime is wired to the PostgreSQL role-permission policy loader. `Server.Protect` composes session authentication with deny-by-default policy evaluation for module routes; module resource resolvers must obtain authoritative resource ownership from server-side storage.
- Tests verify trusted principal construction, rejection of forged identity headers, role-based authorization, cross-user ownership denial, missing policy fail-closed behavior, disabled accounts, and unavailable session storage.
- PostgreSQL integration tests for migration idempotency, user/role reads, session create/revoke, atomic login/audit rollback, audit immutability, and atomic password rotation.
- CI includes PostgreSQL 17 integration tests, race detector, vet, and builds.

## HTTP endpoints

- `POST /api/v1/auth/login`
- `GET /api/v1/auth/session`
- `POST /api/v1/auth/logout`
- `POST /api/v1/auth/password`
- `GET /api/v1/security/roles`
- `GET /api/v1/security/permissions`
- `GET /api/v1/security/roles/{role}/permissions`
- `PUT /api/v1/security/roles/{role}/permissions`

Set `MOMKEN_DATABASE_URL` to enable database-backed authentication. Production configuration requires it. Apply migrations explicitly with `go run ./cmd/migrate`; the API does not silently migrate the database on startup.

## Remaining before Phase 2 acceptance

- Password reset/recovery and administrative session revocation.
- Role creation/deletion and permission-catalog mutation are intentionally not exposed yet; only existing role grants can be replaced.
- Distributed/persistent login throttling for multi-process deployments; current limiter is process-local.
- Full deployment cross-origin policy, including an explicit production origin allow-list and trusted-proxy/TLS deployment contract.
- PostgreSQL-backed IDOR and privilege-escalation tests against real business resources. No document/business routes exist yet, so route-level resource authorization cannot be claimed complete; the reusable guard and principal integration are ready for module routes.
- Persisted ownership-scoped permission rules. Owner permissions are currently supported by the policy model but are not loaded from PostgreSQL.
- Database privilege separation and audit retention/export policy.
- Security review of password policy, cookie domain/path, TLS/proxy assumptions, and secret handling.

No administrator account is seeded by migration. Bootstrap/provisioning policy remains an explicit decision before the first production installation.
