# Contributing

Thanks for helping build Momken Forge.

## Current status

The project is in Phase 0: product foundation. Runtime implementation starts only after the foundation is verified.

## Engineering principles

1. Preserve approved product decisions and ADRs.
2. Keep the Go backend a modular monolith until evidence justifies extraction.
3. Enforce business rules and authorization on the server.
4. Use PostgreSQL constraints and transactions for durable invariants.
5. Use metadata to describe applications, not to bypass database integrity.
6. Apply test-driven development for behavioral changes.
7. Document material architecture changes with an ADR.
8. Never claim a test, benchmark, review, or deployment ran without evidence.

## Branches and commits

Use focused short-lived branches for non-trivial changes and keep main releasable. Use Conventional Commits: feat, fix, docs, test, refactor, build, ci, chore.

## Definition of done

Acceptance criteria met; relevant tests and checks run; security and failure behavior considered; documentation updated; CI green or unavailable checks explicitly reported.

## Security

Never commit credentials, tokens, private keys, production data, or real user information. Report security issues privately with minimal reproduction details.
