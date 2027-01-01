# ADR-001: Modular Monolith

- Status: Accepted
- Decision: Use a Go modular monolith for the initial platform.

The product is early and cross-module transactions matter. Microservices-first adds distributed transactions and operational overhead before independent scaling needs are proven. Use one Go codebase with strict package boundaries and narrow interfaces. API, worker, and scheduler may be separate process entry points. Extraction requires evidence and a new ADR.
