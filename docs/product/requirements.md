# Product Requirements

**Status:** Approved baseline. **Product name:** Momken Forge (working name). **License:** AGPL-3.0.

## Intent

Build an independent application framework for designing, extending, and operating business applications. Combine metadata-driven low-code capabilities with conventional Go and TypeScript development. Frappe concepts may inspire product behavior, but Frappe/ERPNext source, API, database, Python, and runtime compatibility are not goals.

## Goals

- Stable Go runtime and application lifecycle.
- Metadata-defined DocTypes, fields, relations, layouts, and validation.
- Physical PostgreSQL schemas managed through versioned migrations.
- Document lifecycle, auditability, and optimistic concurrency.
- Server-enforced authentication and authorization.
- Vue 3 + TypeScript desk, Studio, forms, lists, and reports.
- Workflow approvals, domain events, background jobs, and scheduler.
- Trusted Go server extensions and browser TypeScript/Vue extensions.
- Arabic RTL-first interface with architecture for English LTR.
- One independently deployed installation per organization.
- Reproducible install, upgrade, backup, and recovery.

## Non-goals for v1

No ERPNext/Frappe compatibility; no Python runtime; no shared multi-tenant SaaS; no microservices-first design; no arbitrary SQL from user report definitions; no untrusted server scripts inside the API process; no custom programming language.

## User groups

Administrators configure instances, users, roles, apps, and settings. Business users process documents. Builders define metadata, forms, workflows, and reports. Developers create Go and TypeScript extensions. Operators install, upgrade, monitor, back up, and restore instances.

## Functional requirements

1. Application registry: register, install, enable, disable, upgrade, uninstall, and resolve app dependencies.
2. Metadata: define versioned DocTypes, fields, relations, child tables, naming, validation, indexes, and layouts.
3. Schema manager: generate explicit PostgreSQL migrations; never silently drop or truncate data.
4. Documents: CRUD, validation, links, naming, submit, cancel, amend, and optimistic concurrency.
5. Identity: users, roles, sessions, authentication, document and field permissions.
6. Desk: workspaces, forms, lists, detail views, filters, and actions.
7. Workflow: states, guarded transitions, approvals, history, rejection.
8. Events/jobs: durable outbox, scheduled work, retry/backoff, idempotency, dead-letter visibility.
9. Reports: allow-listed fields, filters, aggregation, pagination, permission-aware export.
10. Extensions: versioned Go server SDK and browser TypeScript/Vue SDK with declared capabilities.
11. Operations: CLI for app lifecycle, migration, health, backup, restore, diagnostics.
12. Localization: Arabic RTL-first and accessible responsive UI, ready for English LTR.

## Non-functional requirements

Least-privilege security; transactional integrity; recoverable upgrades; explicit module boundaries; structured logs and request IDs; health/readiness and metrics; Linux deployment; documented operator workflows. Performance targets remain hypotheses until benchmarked on a documented workload.

## Release 1.0 acceptance journey

Install a fresh instance; create an administrator and app; define a DocType and form; generate a safe PostgreSQL migration; create and submit a document in RTL Desk; enforce permissions; record a workflow transition; run a permission-filtered report; install a Go extension and browser TypeScript customization; back up and restore with integrity checks.

## Product invariants

Each installation is independent. Server authorization is authoritative. Metadata changes are versioned and migration-backed. Untrusted scripts never execute with server process privileges. Planned functionality is not reported as shipped.
