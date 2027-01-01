# Phase 2 — Identity and Security

**Status:** In progress. This first implementation slice establishes security primitives and testable application contracts; it is not a production-ready authentication deployment.

## Implemented foundation

- Argon2id password hashing with per-password random salts and bounded verification parameters.
- Normalized email lookup and generic invalid-credential responses.
- Opaque random session and CSRF tokens; only SHA-256 token digests are stored through the session repository contract.
- Session expiry checks, logout revocation contract, HttpOnly/SameSite cookie helpers, and configurable Secure cookies.
- Authentication service contracts for user lookup, session persistence, and audit recording.
- Login fails closed if audit recording fails and attempts to revoke the newly created session.
- Deny-by-default RBAC and explicit owner-scoped object authorization.
- Tests for password verification, generic login failures, audit failure rollback, session expiry, CSRF verification, and cross-user object denial.

## Remaining before Phase 2 acceptance

- PostgreSQL-backed user, role, session, and append-only audit repositories with schema migrations and transactional guarantees.
- API login/logout/session endpoints, cookie and CSRF middleware, rate limiting, and security headers.
- User/role administration use cases, password change/reset flows, session revocation across devices, and audit query controls.
- Integration tests against PostgreSQL and HTTP-level IDOR/privilege-escalation tests.
- Security review of cookie policy, CSRF origin checks, login throttling, password policy, and operational secret handling.

The in-memory repositories exist only in tests. The interfaces do not imply that production persistence or API authentication is already wired.
