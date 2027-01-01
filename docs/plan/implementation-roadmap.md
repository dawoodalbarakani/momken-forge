# Implementation Roadmap

**Delivery:** Native sequential. **Architecture:** Go modular monolith. See product requirements and ADRs for approved constraints.

## Phase 0 — Product Foundation

Complete. Public repository, AGPL-3.0 license, requirements, architecture, ADRs, contribution standards, and foundation CI are established.

## Phase 1 — Core Runtime

**Complete and merged to `main`.** Go 1.25.0 baseline; API, worker, scheduler entry points; validated configuration; JSON logging; request IDs; liveness/readiness; JSON 404; graceful API shutdown; cancellation shells; tests. PR #1 merged after all checks passed. Squash commit: `137813b3b427c25a0dc97e4322891a83feb3d6db`.

## Phase 2 — Identity and Security

**In progress.** Argon2id, server-managed sessions, PostgreSQL users/roles/permissions/session/audit persistence, login/session/logout/password-change endpoints, CSRF cookie/header and same-origin checks, server-resolved principals, PostgreSQL-backed policy loading, and a reusable authenticated permission guard for module routes. CI verifies session lifecycle, role permission checks, cross-user ownership denial, fail-closed behavior, PostgreSQL integration, race detection, vet, and builds. Acceptance still requires route-level IDOR/privilege-escalation tests once business resources exist, role/permission administration and bootstrap policy, distributed login throttling, recovery/revocation workflows, and security review.

## Phase 3 — Metadata and Schema Engine

Define DocType/Field schemas and versioning; metadata validation; deterministic schema diff/planning; safe PostgreSQL migrations and migration ledger. Acceptance: safe create/add/index migrations; destructive changes blocked absent explicit approval.

## Phase 4 — Document Engine

Implement CRUD, validation, links, naming, optimistic concurrency, submit/cancel/amend, and transactional audit/outbox. Acceptance: PostgreSQL lifecycle integration tests pass.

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

Keep main releasable. No destructive migration without reviewed plan and backup. No production deployment without separate authorization. No phase completion claim without actual evidence.
