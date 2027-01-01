# ADR-008: Server-Authoritative Security and Extension Trust

- Status: Accepted
- Decision: Enforce authorization on the server; treat Go server extensions as trusted code and browser scripts as untrusted client code.

Enforce policy in APIs, jobs, reports, files, and realtime. Go extension installation is admin-only and reviewed. TypeScript runs in the browser behind a capability-limited SDK. No arbitrary server-side TypeScript in v1. A future isolated runtime requires a separate threat model and ADR.
