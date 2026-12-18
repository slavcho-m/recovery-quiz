# ADR 0004: DynamoDB: one item per session, optimistic locking

Status: Accepted (18 Dec 2026)

## Context

A session is small (at most 12 answers, a frozen result, a few timestamps) and is always read and written as a whole by one client at a time. We need no accepted answer ever lost, safe concurrent writes (two tabs, a retry racing the original), automatic deletion, and about zero cost when idle.

## Decision

A single table with a string partition key `pk`. A session is one item, `SESSION#<id>`, holding the versions, the answers, the status, the frozen result and timestamps. Every write replaces the item with a conditional `PutItem` whose condition is `version = :expected`; a failed condition becomes `409 version_conflict` carrying the current state. Reads are strongly consistent, so a client reads its own write. On-demand billing.

## Alternatives considered

- PostgreSQL on RDS or Aurora. Rejected: it needs a VPC, connection management from short-lived functions (a connection pool service or similar), and has a standing cost while nobody uses the service. Nothing here needs joins, ad-hoc queries or multi-row transactions across sessions.
- One item per answer. Rejected: more writes, a query to read a session, and no single place for an atomic version check.
- Partial updates per field. Rejected: the item is a few hundred bytes to a few KB, so replacing it is simpler and the condition guards the whole.

## Consequences

- Safe concurrency is a single conditional write, proven against the real DynamoDB engine in CI (`integration_test.go`, `TestIntegrationConditionalUpdateConflict`).
- Write cost grows with item size (billed per KB); the item stays small.
- Partition heat is a non-issue: keys are random 128-bit IDs, so load spreads evenly.
- No ad-hoc analytics on the table; that is a deliberate trade-off for an anonymous quiz.
