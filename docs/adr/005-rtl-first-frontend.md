# ADR-005: RTL-First Frontend

- Status: Accepted
- Decision: Build Vue 3 + TypeScript with Arabic RTL as the primary direction.

RTL is a core product requirement, not a later patch. Use logical CSS properties, direction-aware components, localization keys, accessible typography, and responsive layouts. Keep architecture ready for English LTR and test both layout semantics and interaction direction.
