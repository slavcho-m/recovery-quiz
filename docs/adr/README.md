# Architecture decision records

Short records of the decisions that shape the system: the decision, the alternatives considered and the consequences. Each is written so that a reader can check it against the code. The story of when and why each came up is in [`docs/JOURNEY.md`](../JOURNEY.md).

- [One monorepo for backend, web, infrastructure and the API contract](monorepo.md)
- [Go on Lambda: one function with an internal router](one-lambda-internal-router.md)
- [API Gateway HTTP API in front of the Lambda, not a Function URL](http-api-over-function-url.md)
- [DynamoDB: one item per session, optimistic locking](dynamodb-single-item-optimistic-locking.md)
- [Idempotent session start with a DynamoDB transaction](idempotent-start-transact-write.md)
- [The questionnaire is versioned, FHIR-shaped data checked by a validator](questionnaire-as-versioned-data.md)
- [Exactly 12 adaptive questions, proven by the validator](exactly-12-adaptive-questions.md)
- [Equal weights for the four domains](equal-domain-weights.md)
- [Exact arithmetic with one rounding step](exact-arithmetic.md)
- [FHIR only at the boundaries, plus an exporter to S3](fhir-at-the-boundaries-and-exporter.md)
- [CloudFront as the single origin: no CORS, strict CSP](cloudfront-single-domain-csp.md)
- [A customer-managed KMS key for the data](customer-managed-kms-key.md)
- [Thirty-day retention: TTL plus an expiry check in the service](retention-ttl-and-service-side-expiry.md)
- [Docker for development and CI, a zip for Lambda](docker-for-dev-zip-for-lambda.md)
- [Keyless deploys: GitHub OIDC, an execution-role split, an immutable-ID subject](keyless-oidc-role-split.md)
- [Anonymous by design: no identifiers, no longitudinal comparison](anonymous-by-design.md)
- [Not raising the Lambda concurrency cap for the demo](not-raising-the-lambda-concurrency-cap.md)
