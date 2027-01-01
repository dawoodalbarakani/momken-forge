# Security and Extension Model

## Principles

Least privilege and deny by default. Server authorization is authoritative. Validate all untrusted input. Treat metadata, packages, uploaded files, and browser input as untrusted until validated. Keep secrets out of logs, source control, and API responses. Audit security-sensitive actions.

## Authentication

Initial design uses secure server-managed sessions with opaque random identifiers. Cookies are HttpOnly, Secure in production, and SameSite configured. Apply CSRF protection to cookie-authenticated state-changing requests. Password hashing uses Argon2id with reviewed parameters and migration support. MFA and external identity providers require future decisions; they are not Phase 0 features.

## Authorization

Support roles, operation permissions, document ownership/conditions, and field-level read/write policies. Enforce in API use cases, background jobs, exports, realtime subscriptions, and file downloads. Apply permission predicates before pagination and aggregation to avoid leaking counts or records. Hiding controls in the UI is not access control. The HTTP runtime exposes a reusable `Server.Protect` guard that composes server-managed session authentication with the current PostgreSQL role-permission policy. Module resource resolvers must load the target record and its owner from trusted server-side storage; they may use `httpapi.PrincipalFromRequest` to obtain the authenticated user identity. Client-provided user IDs and role headers are never authoritative. Missing policy infrastructure fails closed. Existing auth endpoints are not business-resource endpoints, so object-level IDOR verification remains an acceptance gate for the document engine and subsequent modules.

## Metadata and query safety

Validate metadata before activation. Select dynamic identifiers only from trusted registered metadata and quote them safely in the database layer. Parameterize values. Standard reports cannot execute arbitrary SQL. Apply limits to filters, joins, row counts, execution time, and exports.

## Extension trust model

### Go server extensions

Go extensions execute inside the server trust boundary and are trusted code, not sandboxed code. Installation is administrator-only and requires provenance/checksum verification, compatible SDK/API versions, and declared capabilities. Prefer statically registered modules or separate binaries behind a narrow RPC contract. Do not rely on portable support for Go plugin binaries across operating systems and toolchains.

### TypeScript/Vue client extensions

Client scripts run in the browser and never receive server secrets. Expose a capability-limited SDK for forms, lists, workspace actions, and API calls. Enforce authorization on every server operation. Apply CSP, output sanitization, dependency review, and compatibility checks.

### Server-side TypeScript

Arbitrary server-side TypeScript is out of scope for v1. A future runtime requires a separate threat model, isolation, resource limits, capability-based access, network/filesystem restrictions, audit, and explicit ADR. Never run arbitrary scripts inside the API process.

## Files and secrets

Validate content signatures, size, extension, MIME type, and access rights. Use generated storage keys and private-by-default access. Inject secrets at runtime; never store them in app metadata or committed examples.

## Security verification

Before release, threat-model authentication, document authorization, extension installation, metadata-driven DDL, report execution, file access, and backups. Add negative tests for IDOR, privilege escalation, CSRF, XSS, SQL injection, path traversal, and cross-user resource access.
