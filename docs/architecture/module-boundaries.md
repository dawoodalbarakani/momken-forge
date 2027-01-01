# Module Boundaries and Contracts

## Dependency rules

- Transport depends on application interfaces, not database internals.
- Application use cases orchestrate domain modules.
- Domain modules own invariants and expose narrow interfaces.
- Infrastructure implements repository, clock, queue, storage, and notification ports.
- Cross-module calls use public Go interfaces or typed domain events.
- No cyclic imports; shared packages remain small.

## Responsibility matrix

| Module | Owns | Must not own |
|---|---|---|
| application | app lifecycle, manifests, dependency graph | HTTP routing |
| metadata | DocType definitions and validation | arbitrary SQL |
| schema | metadata-to-DDL plans and migrations | UI rendering |
| document | lifecycle and document invariants | credentials |
| identity | users, credentials, sessions | document rules |
| authorization | policy evaluation and decisions | UI-only enforcement |
| workflow | states, transitions, approval history | storage internals |
| query | safe query specification | arbitrary user SQL |
| reports | report definitions and exports | permission bypass |
| events | outbox and event contracts | volatile-only guarantees |
| jobs | worker execution and retries | domain ownership |
| files | metadata and storage adapters | bypassing access checks |
| extensions | manifests, capabilities, compatibility | unrestricted host access |
| audit | append-only audit records | business document mutation |

## Conceptual contracts

MetadataProvider resolves immutable validated metadata. SchemaPlanner produces reviewable migration plans. DocumentRepository persists within caller-owned transactions. AuthorizationService evaluates operation/resource/field access. WorkflowService validates transitions. OutboxWriter persists events in the active transaction. JobDispatcher dispatches durable work. FileStore stores bytes under generated keys. ExtensionRegistry registers declared, compatible capabilities. Final Go signatures are defined in implementation phases.

## Submit operation

Application layer resolves document and metadata; authorization checks submit; document validates fields and links; workflow validates transition; document persists state/version; audit records operation; event module writes outbox in the same transaction; worker dispatches side effects after commit.

## Errors

Use typed errors for validation, not found, conflict, forbidden, invalid transition, dependency failure, and migration failure. Transport maps them to stable API codes. Internal errors must not leak SQL, secrets, stack traces, or private payloads.
