# ADR 0005: Idempotent session start with a DynamoDB transaction

Status: Accepted (18 Dec 2026)

## Context

A double click or a client retry after a lost response must not create two sessions, and a failure half-way must not leave an orphan.

## Decision

`POST /v1/sessions` accepts an `Idempotency-Key` header (8 to 64 characters: letters, digits, `-`, `_`). With a key, the session item and a key item `IDEMP#<key>` are written in one `TransactWriteItems` call. The session put requires `attribute_not_exists(pk)`; the key put requires `attribute_not_exists(pk) OR #ttl < :now`, so a key is reusable after its 24-hour lifetime even if DynamoDB has not removed the item yet. If only the key condition fails, the stored session is returned with `Idempotent-Replayed: true`. Two requests at the same instant can make DynamoDB report a transaction conflict; the store waits 10 to 50 ms (jittered) and retries once.

## Alternatives considered

- Two separate writes. Rejected: an orphan (session stored, key not) or two sessions from two parallel requests are both possible.
- Client-chosen session IDs. Rejected: the session ID is the credential, so the server must choose it from a secure random source.
- No idempotency. Rejected: harmless to correctness but wasteful, and the brief names double submit explicitly.

## Consequences

- A transactional write costs twice a standard write; only the start request pays it.
- The API role needs `ConditionCheckItem` as well (it has it, nothing more).
- Proven by unit tests with a fake and by `TestIntegrationIdempotentCreateUnderConcurrency` against DynamoDB Local.
