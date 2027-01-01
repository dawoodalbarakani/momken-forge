# ADR-007: REST/OpenAPI and WebSocket

- Status: Accepted
- Decision: Versioned REST API with OpenAPI; WebSocket for authorized realtime notifications.

Expose REST under /api/v1 with consistent error envelopes, request IDs, pagination, explicit filtering, idempotency where appropriate, and rate limits. Authorize both realtime subscriptions and message delivery. Realtime is supplemental, not the source of truth.
