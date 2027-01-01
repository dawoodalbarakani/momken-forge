# ADR-006: PostgreSQL, Redis, and Transactional Outbox

- Status: Accepted
- Decision: PostgreSQL is the system of record; Redis is supporting infrastructure; use a transactional outbox.

Persist document changes, audit records, and outbox events in one PostgreSQL transaction. Workers dispatch outbox records through Redis-backed processing with idempotency, retry/backoff, and dead-letter visibility. Redis is not the durable business-event source.
