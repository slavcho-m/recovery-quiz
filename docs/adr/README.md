# Architecture decision records

Short records of the decisions that shape the system: context, decision, alternatives considered, consequences. Each is written so that a reader can check it against the code. The story of when and why each came up is in [`docs/JOURNEY.md`](../JOURNEY.md).

| ADR | Decision |
|---|---|
| [0001](0001-monorepo.md) | One monorepo for backend, web, infrastructure and the API contract |
| [0002](0002-one-lambda-internal-router.md) | Go on Lambda: one function with an internal router |
| [0003](0003-http-api-over-function-url.md) | API Gateway HTTP API in front of the Lambda, not a Function URL |
| [0004](0004-dynamodb-single-item-optimistic-locking.md) | DynamoDB: one item per session, optimistic locking |
| [0005](0005-idempotent-start-transact-write.md) | Idempotent session start with a DynamoDB transaction |
| [0006](0006-questionnaire-as-versioned-data.md) | The questionnaire is versioned, FHIR-shaped data checked by a validator |
| [0007](0007-exactly-12-adaptive-questions.md) | Exactly 12 adaptive questions, proven by the validator |
| [0008](0008-equal-domain-weights.md) | Equal weights for the four domains |
| [0009](0009-exact-arithmetic.md) | Exact arithmetic with one rounding step |
| [0010](0010-fhir-at-the-boundaries-and-exporter.md) | FHIR only at the boundaries, plus an exporter to S3 |
| [0011](0011-cloudfront-single-domain-csp.md) | CloudFront as the single origin: no CORS, strict CSP |
| [0012](0012-customer-managed-kms-key.md) | A customer-managed KMS key for the data |
| [0013](0013-retention-ttl-and-service-side-expiry.md) | Thirty-day retention: TTL plus an expiry check in the service |
| [0014](0014-docker-for-dev-zip-for-lambda.md) | Docker for development and CI, a zip for Lambda |
| [0015](0015-keyless-oidc-role-split.md) | Keyless deploys: GitHub OIDC, an execution-role split, an immutable-ID subject |
| [0016](0016-anonymous-by-design.md) | Anonymous by design: no identifiers, no longitudinal comparison |
| [0017](0017-not-raising-the-lambda-concurrency-cap.md) | Not raising the Lambda concurrency cap for the demo |
