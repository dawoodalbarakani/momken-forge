# ADR-002: Metadata and Physical Tables

- Status: Accepted
- Decision: Map metadata-defined DocTypes to physical PostgreSQL tables.

A universal EAV or JSON-only store weakens relational constraints and reporting. Metadata defines fields, relationships, layouts, validation, naming, and indexes. The schema manager generates explicit versioned migrations. JSONB is reserved for nested/flexible values where justified. Destructive changes require explicit review and recovery guidance.
