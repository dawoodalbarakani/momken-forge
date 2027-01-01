# Phase 0 — Product Foundation

## Objective

Create the public project home, persist the approved product and architecture baseline, and establish minimum repository quality gates before runtime implementation.

## Approved settings

- Public repository: dawoodalbarakani/momken-forge.
- License: AGPL-3.0.
- Delivery: native sequential implementation.
- Backend: Go; frontend: Vue 3 + TypeScript.
- Database: PostgreSQL; cache/jobs: Redis.
- Deployment: single-instance.
- UI: Arabic RTL-first.
- Extensions: trusted Go server extensions plus TypeScript/Vue client extensions.
- Frappe/ERPNext compatibility: not required.

## Work items

- [x] Create public GitHub repository.
- [x] Apply AGPL-3.0 license and verify LICENSE contents and GitHub license metadata.
- [x] Add product requirements.
- [x] Add architecture and module boundaries.
- [x] Add security and extension model.
- [x] Record accepted ADRs.
- [x] Add implementation roadmap.
- [x] Add contribution and repository conventions.
- [x] Add initial GitHub Actions repository-hygiene workflow.
- [x] Verify README documentation targets are present in the committed tree.
- [x] Verify GitHub Actions run #1: Foundation CI — Repository hygiene succeeded.

## Verification evidence

- Foundation commit: 251fad6decf4fa8380f7cfb687334ea3398245c0.
- Workflow run: https://github.com/dawoodalbarakani/momken-forge/actions/runs/53163566720.
- Job result: success. Checkout, required-file/license checks, and committed-whitespace check all completed successfully.

## Acceptance criteria

1. Repository is publicly accessible.
2. GitHub reports AGPL-3.0.
3. README links resolve to committed canonical docs.
4. CI runs on main pushes and pull requests and the initial push run passed.
5. No credentials or environment-specific secrets were added in the Phase 0 changes.
6. Product decisions and out-of-scope items are explicit.
7. No runtime feature is claimed as implemented.

## Exit report

Phase 0 product foundation is complete. Runtime implementation begins in Phase 1; no runtime feature is claimed as shipped.
