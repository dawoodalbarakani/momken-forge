# System Architecture

**Architecture:** Go modular monolith. **Frontend:** Vue 3 + TypeScript + Vite. **Data:** PostgreSQL. **Supporting services:** Redis and file/object storage.

## Deployment context

Each deployment is one independent installation for one organization, with its own configuration, database, cache/job infrastructure, storage, secrets, backup, and upgrade lifecycle. On-premises and private-cloud installations are supported as deployment targets; shared multi-tenant SaaS is out of scope for v1.

## Architecture choice

Choose a modular monolith because the product is early, cross-module transactions matter, and one installation must remain simple to operate. API, worker, and scheduler can be separate process entry points built from the same codebase. Microservices-first is rejected because it introduces distributed transactions and deployment overhead before independent scaling needs are proven. Future extraction requires operational evidence and an ADR.

## Logical layers

1. Presentation: Vue Desk, Studio, component system, TypeScript SDK.
2. Transport: REST API, OpenAPI, WebSocket gateway.
3. Application: use cases, commands, queries, orchestration, transaction boundaries.
4. Domain: application registry, metadata, schema, documents, identity, authorization, workflow, query, reports, events, jobs, files, extensions, audit.
5. Infrastructure: PostgreSQL, Redis, object storage, clock, notification adapters.

Transport handlers must not own business rules. Domain modules must not import HTTP or UI concerns.

## Core modules

- Application Registry: manifests, dependencies, lifecycle, compatibility.
- Metadata: DocType/field definitions, validation, immutable metadata versions.
- Schema Manager: reviewable PostgreSQL DDL plans and migrations.
- Document: persistence, validation, naming, submit/cancel/amend, concurrency.
- Identity: users, credentials, sessions.
- Authorization: role, document, ownership, field policies.
- Workflow: states, transitions, approvals, history.
- Query: allow-listed filters, sorting, pagination, permission-aware planning.
- Reports: definitions, execution, export.
- Events: transactional outbox and delivery attempts.
- Jobs: workers, retry/backoff, scheduling, dead-letter state.
- Files: metadata, storage abstraction, access control.
- Extensions: manifest, capabilities, compatibility, registration.
- Audit: append-only security and business records.

## Request and transaction flow

Authenticate and resolve principal; validate transport input; resolve metadata; authorize operation and fields; begin transaction; execute domain operation; persist document, audit, and outbox event in the same transaction; commit; dispatch side effects asynchronously. Consumers must be idempotent. In-memory publication is not a durable event guarantee.

## Data architecture

PostgreSQL is the system of record. Default storage is a physical table per DocType generated through versioned migrations. JSONB is reserved for nested or flexible values, not used as a universal EAV replacement. Use stable identifiers, foreign keys, unique/check constraints, indexes, explicit migration versions, and optimistic concurrency. Metadata registry tables describe schema and UI definitions; business records live in generated tables.

## API and realtime

Expose versioned REST under /api/v1 and publish OpenAPI. Use consistent machine-readable errors, request IDs, pagination, explicit filters, idempotency where appropriate, and rate limits. WebSocket notifications are supplemental; authorize both subscriptions and delivery.

## Redis and jobs

Redis supports cache, transient coordination, and job transport. PostgreSQL outbox is the durable record of event intent. Workers use retry/backoff, idempotency, and dead-letter visibility.

## Files

Provide local filesystem and optional S3-compatible storage adapters. Store metadata and ownership in PostgreSQL. Validate size, extension, content signature, MIME type, and authorization; do not trust client-provided content type.

## Frontend

Vue 3 + TypeScript + Vite. Surfaces: Desk, Studio, Developer, Administration. Use logical CSS properties, direction-aware components, accessible typography, localization keys, responsive layouts, and RTL as the default. Avoid left/right-specific layout assumptions.

## Observability and operations

Structured JSON logs, request/correlation IDs, liveness/readiness, metrics for HTTP, DB, Redis, jobs, and outbox lag. Never log credentials, tokens, secrets, or private document payloads. Use expand/contract migrations where possible. Document rollback limits; irreversible data migrations require verified recovery procedures.

## Performance

Read p95 under 150 ms and write p95 under 250 ms are provisional hypotheses only. Establish benchmark datasets, hardware profiles, and repeatable tests before making them release gates.
