# Implementation Roadmap

**Delivery:** Native sequential. **Architecture:** Go modular monolith. See product requirements and ADRs for approved constraints.

## Phase 0 — Product Foundation

Finalize product requirements and architecture; create public repository and AGPL-3.0 license; add ADRs, contribution standards, repository conventions, and initial CI. Acceptance: public repo, correct license, documentation links, and green foundation CI.

## Phase 1 — Core Runtime

**Complete on `feat/phase-1-core-runtime`.** Pin Go 1.25.0. Establish API, worker, and scheduler process entry points; validated environment configuration; JSON structured logging; request IDs; liveness/readiness endpoints; a stable JSON 404 error envelope; graceful API shutdown; worker/scheduler signal cancellation; and unit/integration tests. Dependency-backed readiness probes remain deferred until PostgreSQL and Redis are introduced. Verification: Go CI run #19 passed unit tests, race detector, `go vet`, and all three process builds on commit `ce49ba577c9b3315186930bdf8d9190cde5308c8`. PR #1 remains open; the phase is implemented but not yet merged to `main`.

## Phase 2 — Identity and Security

Implement users, credentials, secure sessions, password hashing, roles, authorization contracts, and audit. Acceptance: authentication and negative authorization tests pass, including object-level denial.

## Phase 3 — Metadata and Schema Engine

Define DocType/Field schemas and versioning; metadata validation; deterministic schema diff/planning; safe PostgreSQL migrations and migration ledger. Acceptance: safe create/add/index migrations; destructive changes blocked absent explicit approval.

## Phase 4 — Document Engine

Implement CRUD, naming, links, validation, optimistic concurrency, submit/cancel/amend, and transactional audit/outbox. Acceptance: PostgreSQL lifecycle integration tests pass.

## Phase 5 — Desk and Form Engine

Establish Vue/Vite workspace and RTL design tokens; authenticated shell, navigation, metadata-driven forms, lists, detail views, validation, accessibility. Acceptance: create/edit/list in Arabic RTL with server validation.

## Phase 6 — Workflow Engine

Implement definitions, states, guarded transitions, approvals, history, notifications. Acceptance: invalid and unauthorized transitions rejected; valid transitions audited.

## Phase 7 — Events, Jobs, Scheduler

Implement outbox relay, Redis worker transport, retry/backoff, idempotency, dead-letter inspection, scheduled jobs. Acceptance: committed events survive process failure; retries deterministic.

## Phase 8 — Query and Reports

Implement allow-listed query specifications, permission-aware filters, saved reports, aggregation, export. Acceptance: limits and row permissions apply to list and report paths.

## Phase 9 — Extension SDK

Implement app manifests, compatibility checks, Go extension registration, TypeScript/Vue SDK, capabilities, lifecycle. Acceptance: sample extensions install and undeclared capabilities are denied.

## Phase 10 — Developer Studio

Implement DocType, form/list, workflow, and report designers with preview and validation. Acceptance: builders configure and publish an app without direct DB edits.

## Phase 11 — Production Readiness

Complete installer, container deployment, upgrades, backup/restore verification, observability, security review, performance tests, and operator docs. Acceptance: clean install and recovery scenario passes on documented Linux.

## Delivery rules

Keep main releasable; use focused branches for non-trivial changes. No destructive migration without reviewed plan and backup. No production deployment without separate authorization. No phase completion claim without actual evidence.
