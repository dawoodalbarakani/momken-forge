# ADR-004: Single-Instance Deployment

- Status: Accepted
- Decision: One independent installation per organization.

Each instance owns its configuration, database, cache/job infrastructure, storage, secrets, backup, and upgrade lifecycle. Shared multi-tenant SaaS is not in v1. Centralized SaaS billing and shared-tenant operations are deferred.
