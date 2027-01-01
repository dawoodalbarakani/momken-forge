# ADR-003: Go Server and TypeScript Client Extensions

- Status: Accepted
- Decision: Support trusted Go server extensions and TypeScript/Vue browser extensions.

Go extensions are trusted server code, installed by an administrator with provenance, compatibility, and capability declarations. Prefer statically registered modules or isolated external binaries over platform-sensitive Go plugin assumptions. TypeScript extensions run in the browser behind a capability-limited SDK. Server-side TypeScript sandbox is excluded from v1.
