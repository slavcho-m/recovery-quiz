# ADR 0013: Thirty-day retention: TTL plus an expiry check in the service

Status: Accepted (18 Dec 2026)

## Context

Anonymous sessions should not live forever, and the promise made to the user ("deleted automatically 30 days after your last activity") has to hold in code. DynamoDB TTL deletion is lazy: an expired item can stay readable for days.

## Decision

A session's lifetime is 30 days after its last write (`session.Lifetime`); every write extends it. The item carries a `ttl` epoch so DynamoDB removes it eventually. The service does not trust that: `load` refuses a session whose `expiresAt` has passed with `410 session_expired`. Idempotency keys live 24 hours and the store ignores an expired key item. The export bucket expires objects after 30 days (and non-current versions after 1 day).

## Alternatives considered

- Rely on TTL alone. Rejected: a session could be read after its promised end.
- A scheduled cleanup job. Rejected: TTL is built in and free.

## Consequences

- Unreadable at 30 days is guaranteed by code; physical removal follows from TTL, typically within days.
- Point-in-time recovery is on (35 days), so a restorable copy of a TTL-deleted session can exist for up to 35 days. The README says so under limits; a deployment with a strict deletion promise would shorten or disable PITR for this table.
