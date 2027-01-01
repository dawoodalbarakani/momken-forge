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
- [x] Apply AGPL-3.0 license.
- [x] Add product requirements.
- [x] Add architecture and module boundaries.
- [x] Add security and extension model.
- [x] Record accepted ADRs.
- [x] Add implementation roadmap.
- [x] Add contribution and repository conventions.
- [x] Add initial GitHub Actions repository-hygiene workflow.
- [ ] Verify the GitHub Actions run and resolve failures.
- [ ] Confirm documentation links and license metadata in GitHub.

## Acceptance criteria

1. Repository is publicly accessible.
2. GitHub reports AGPL-3.0.
3. README links resolve to canonical docs.
4. CI runs on main pushes and pull requests.
5. No credentials or environment-specific secrets are committed.
6. Product decisions and out-of-scope items are explicit.
7. No runtime feature is claimed as implemented.

## Exit report

Phase 0 is complete only after repository state and CI results are checked. A committed workflow file alone is not proof that CI passed.
