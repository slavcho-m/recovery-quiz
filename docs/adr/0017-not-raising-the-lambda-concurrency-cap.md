# ADR 0017: Not raising the Lambda concurrency cap for the demo

Status: Accepted (18 Dec 2026)

## Context

A new AWS account starts with a low Lambda concurrency limit; on this account the quota shows 10 concurrent executions. The predicted campaign spike needs about 12 (see the scalability section of the README).

## Decision

Do not request a quota increase for the demo, and do not reserve concurrency (reserving any would fail the deploy at this cap). Document the prediction and the mitigation instead: request an increase (to 1,000), which needs no code change. The stack already alarms on the function's `Throttles` metric (`LambdaThrottlesAlarm`), and API throttling stays as abuse protection.

## Alternatives considered

- Request the increase now. Rejected: the demo does not need it, and the documented prediction is more instructive than a quiet fix.
- Design around the cap (queueing, batching). Rejected: over-engineering for a limit that is an account setting.

## Consequences

- If the demo were hit by a real spike, some requests would be throttled and fail. The web app shows its error state with a Retry button, and a retry is safe because writes are idempotent. (The API client retries automatically only network errors and 502/503/504.)
- The API Gateway route throttle (50 requests per second, burst 100) would also limit a spike of that size; both are raised by configuration, not code.
