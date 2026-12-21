# Recovery Quiz

A short quiz about sleep, training, wellbeing and stress. Twelve adaptive questions end in a 0-100 recovery score, a score for each of the four areas, and two or three suggestions, each showing the answers that triggered it. The backend is Go on AWS Lambda, fully serverless, defined as code and deployed by a keyless pipeline. There is a web app and a React Native (Expo) app on the same API.

This README explains the decisions and the reasoning behind them. The technical detail lives in the linked documents.

- Live: <https://quiz.mickovski.com>
- Rundown page, an interactive walk through the system: <https://quiz.mickovski.com/rundown>
- Deep dives: [architecture](docs/ARCHITECTURE.md), [development and tests](docs/DEVELOPMENT.md), [scalability and cost](docs/SCALABILITY.md), [decision records](docs/adr/README.md), [evidence](docs/evidence.md), [how it was built, step by step](docs/JOURNEY.md)

> This quiz is for general information and self-reflection only. It is not medical advice and does not diagnose, treat or prevent any condition.

## Run it

You need Go 1.26, Node 22 or newer with npm, and Docker. No AWS account is needed.

| Step | With Make | Without Make |
|---|---|---|
| Check the tools, install every dependency (once) | `make setup` | `sh scripts/setup.sh` (macOS, Linux), `scripts\setup.cmd` (Windows) |
| Start DynamoDB Local, the API and the web app; Ctrl+C stops all | `make dev` | `npm run dev` |
| The same without Docker, sessions in memory | `make dev-memory` | `npm run dev:memory` |
| Go tests | `make test` | `go -C backend test ./...` |
| Web unit tests | `npm test` | `npm test` |
| The mobile app, in Expo Go on your phone | `cd mobile`, then `npx expo start` | the same |

The web app prints its address (usually <http://localhost:5173>). Integration, end-to-end and accessibility tests, the content validator and the mobile app: [docs/DEVELOPMENT.md](docs/DEVELOPMENT.md).

## The mobile app

A React Native app built with Expo (`mobile/`) has the same design as the web app on a phone and talks to the same API through the same generated client. It was developed and checked in Expo Go, which runs the app straight from a development server without packaging it, so it is shown here as a recording made in Expo Go on an Android phone:

https://github.com/user-attachments/assets/46aa14e8-760a-4ceb-9a87-c82345580bb1

Taking it from here to real devices:

- **Android.** A release build signed with the project's own key, distributed to testers through Firebase App Distribution, which handles versions, release notes and tester invites. A Google Play developer account then covers the Play Store, starting with its closed testing tracks.
- **iPhone.** Every native iOS install, including test builds, needs the Apple Developer Program. With it, TestFlight covers testers and App Store review covers the release.
- **Both** can be built from this project as it is with EAS Build (Expo's build service), so neither needs a change to the app's code.

## The decisions, and why

### Fully serverless, one Lambda with an internal router

**Decision.** CloudFront, S3, API Gateway, Lambda, DynamoDB, KMS, SQS and SNS, all in one SAM template (`infra/template.yaml`). The API is one Go function with the standard library's router; the same handler runs as a plain HTTP server on a laptop.

**Why.** Traffic for a quiz is spiky and mostly idle: nothing runs, and nothing bills for compute, while nobody uses it. One function means one shared pool of warm instances instead of eight, and adding an endpoint never touches the infrastructure. No framework, so every line stays explainable.

**Trade-off.** All routes share one execution role; it is already minimal, and a part is split out only when it scales or needs different permissions, as the FHIR exporter already is. Details: [architecture](docs/ARCHITECTURE.md), [ADR: one Lambda](docs/adr/one-lambda-internal-router.md), [ADR: HTTP API over a Function URL](docs/adr/http-api-over-function-url.md).

### DynamoDB: one item per session, optimistic locking

**Decision.** One table. A session is one item, written whole with the condition `version = expected`. The start is a transaction with an idempotency key.

**Why.** The data is one small record per session, read and written whole by one client at a time. What matters is that no accepted answer is ever lost, concurrent writes are safe, and sessions expire on their own, with no standing cost and no connection pool for short-lived functions. Conditional writes, transactions, TTL and on-demand billing give exactly that.

**Trade-off.** No joins or ad-hoc queries. An anonymous quiz does not need them, and once a product needs queries across patients, the record system is the right place for them. PostgreSQL on RDS would have added a VPC, connection pooling and an idle cost. Details: [storage model](docs/ARCHITECTURE.md#storage), [ADR: one item, optimistic locking](docs/adr/dynamodb-single-item-optimistic-locking.md).

### A contract-first API, shared by both clients

**Decision.** `api/openapi.yaml` is written first and is the single source of truth. The typed client in `packages/api-client` is generated from it and used by the web app and the mobile app alike.

**Why.** The server and two clients must never disagree. CI fails if the generated types drift from the spec, and a contract test validates every response the server produces in any test against it. Errors are RFC 9457 problem documents with a stable `code` that clients branch on.

**Trade-off.** Changing the API means changing the spec first, which is the point. The mobile app is not built in CI (see [limits](#limits)). Details: [API reference](docs/ARCHITECTURE.md#api).

### Questions and scoring are versioned data, and the length is proven

**Decision.** The questionnaire and the scoring rules are JSON files embedded in the binary, checked by a validator the service refuses to start without. Everyone answers exactly 12 questions: four openers, then two follow-ups per area chosen by the answers, weakest area first.

**Why.** A fixed length keeps scores fair: every area always has three scored questions. The validator proves the length structurally, area by area, instead of trusting it; a question that would create a shorter path is rejected before it ships. All 1,296 possible question sets are run through the real engine in a test. Storing versions means every result can be re-scored and audited.

**Trade-off.** Content changes go through the validator and a new version, never a quick edit. Details: [the quiz engine](docs/ARCHITECTURE.md#the-quiz-engine), [ADR: versioned data](docs/adr/questionnaire-as-versioned-data.md), [ADR: exactly 12 questions](docs/adr/exactly-12-adaptive-questions.md).

### Exact, explainable scores

**Decision.** Integer points, exact fractions, one rounding per displayed number. Equal weights for the four areas. Every suggestion carries the answers that triggered it and its evidence references.

**Why.** The same answers must give the same score on any machine; floating-point can flip a band at its edge. No published study defines how to weight sleep, training, wellbeing and stress, so equal weights are the honest default, held as data. A result a person cannot trace back to their answers is not useful to them or to whoever reviews it.

**Trade-off.** The weights, the band edges and the answer points are design choices, not evidence-derived, and are presented as such. Details: [scoring and suggestions](docs/ARCHITECTURE.md#scoring), [ADR: exact arithmetic](docs/adr/exact-arithmetic.md), [ADR: equal weights](docs/adr/equal-domain-weights.md), [evidence and question design](docs/evidence.md).

### FHIR only at the boundaries, with a working exporter

**Decision.** Inside, the app uses its own simple model. At the edges it speaks FHIR R4: the questionnaire is served as a FHIR Questionnaire, a finished quiz downloads as a QuestionnaireResponse, and on completion DynamoDB Streams triggers an exporter Lambda that writes that response to an encrypted S3 bucket, with retries and a dead-letter queue.

**Why.** Completed answers are meant to reach a medical record system, and FHIR is the common language for that hand-off. Building the exporter shows the seam working, not only drawn. The official HL7 validator checks the produced files in CI.

**Trade-off.** The exporter is a file drop standing in for a real integration; connecting a specific record system means writing one adapter. Details: [ADR: FHIR at the boundaries](docs/adr/fhir-at-the-boundaries-and-exporter.md).

### Resilience

The brief names three situations. Each maps to a mechanism and to the tests that prove it.

| Requirement | Mechanism | Tests |
|---|---|---|
| **Refresh** | The server is the source of truth. The client keeps only the session ID (`localStorage` on the web, AsyncStorage on the phone, key `rq.sessionId`). On load, `GET /v1/sessions/{id}` returns the state and the next question, and the app offers "Pick up where you left off?". An expired session (410) clears the stored ID and shows a calm message. | `web/e2e/quiz.spec.ts` ("a refresh mid-quiz offers to resume on the same question"); `web/src/app/App.test.tsx` ("a stored session shows Resume...", "a 410 shows the expiry screen and clears storage"); `TestStartAndResume`; `TestGetAndNotFound`, `TestExpired` |
| **Double submit: double click** | The option locks while its request is in flight, so a second tap sends nothing. | `web/e2e/quiz.spec.ts` ("a double click on an option saves once"); `web/src/app/App.test.tsx` ("a double tap sends one request") |
| **Double submit: retry after a lost response** | An identical answer is a no-op that returns the current state, checked before the version, so the retry is not a conflict. | `TestIdenticalAnswerIsANoOp`, `TestRetryOfALostAnswerResponseIsNotAConflict`, `TestAnswerSameValueTwiceKeepsTheVersion`, `TestRetryOfALostAnswerResponseThroughTheAPI` |
| **Double submit: two writers (two tabs)** | Every write carries `expectedVersion` and is a conditional write. The loser gets `409` with the current state, and the app adopts it silently. | `TestVersionConflictReturnsTheCurrentState`, `TestVersionConflictCarriesTheState`, `TestIntegrationConditionalUpdateConflict` (real DynamoDB engine); `web/src/app/App.test.tsx` ("a 409 silently adopts the returned state") |
| **Double submit: double start** | `Idempotency-Key` plus a DynamoDB transaction: the session and the key are written together or not at all, and a parallel request with the same key replays the first session. | `TestStartIdempotencyKey`, `TestStartReplay`, `TestCreateWithKeyIsOneTransaction`, `TestIntegrationIdempotentCreateUnderConcurrency` |
| **Double submit: double complete** | Completing a completed session returns the frozen result. | `TestCompleteIsIdempotentAndFreezesTheResult`, `TestCompleteAndResult` |
| **Invalid input** | Strict bodies: JSON only, 8 KiB cap, no unknown fields, one object. Answers are checked against the question: known, enabled, a real option. A session ID that cannot exist gets the same 404 as an unknown one. | `TestAnswerProblems` (about 15 malformed and invalid bodies), `TestValidateAnswerErrorCodes`, `FuzzApply`, `TestInvalidIdempotencyKey` |
| **Network failure** | The API client retries only network errors, timeouts and 502/503/504, at most twice; the app keeps the selection and offers Retry. Retries are safe because writes are idempotent. | `packages/api-client/src/client.test.ts`; `web/src/app/App.test.tsx` ("offline keeps the selection and Retry recovers") |
| **The live deployment** | After every deploy a smoke test walks a whole quiz through the public host. | `backend/cmd/smoke`; the `deploy` job in `.github/workflows/ci-cd.yml` |

The Go tests live in `backend/internal/session`, `backend/internal/httpapi`, `backend/internal/questionnaire` and `backend/internal/store/dynamo`. The full answer path, check by check: [answering one question](docs/ARCHITECTURE.md#answering-one-question).

### Function size and scale, measured rather than guessed

**Decision.** The API runs at 128 MB, with its DynamoDB connection primed during start-up.

**Why.** Measured with Lambda Power Tuning, warm requests are I/O-bound: about 4.7 ms at every size from 128 to 1024 MB, so more memory buys no speed. The cold start was the real cost: 1.5 seconds at 128 MB, because setting up the DynamoDB connection needs CPU. Priming it during start-up brings the whole cold path to about 257 ms, the same as 1024 MB, at an eighth of the cost. Estimated cost: about $39 per million completed quizzes.

**Trade-off.** Under a big spike, the architecture is not what breaks first; two account settings are: the new-account Lambda concurrency cap of 10 and the API's abuse throttle of 50 requests per second. Both are raised by configuration, not code, and the cap is deliberately left as it is for a demo. Details: [scalability and cost](docs/SCALABILITY.md), [ADR: concurrency cap](docs/adr/not-raising-the-lambda-concurrency-cap.md).

### Security: one origin, nothing third-party, no keys

**Decision.** CloudFront serves the site and forwards `/v1/*` to the API, so the browser sees one origin. A strict content security policy, no third-party scripts, fonts or analytics, no identifiers collected. GitHub deploys with short-lived OIDC tokens; no AWS key exists anywhere. Data is encrypted with a customer-managed key usable only through DynamoDB and S3.

**Why.** One origin means no CORS, TLS ends at the edge, and a firewall can be added in one place. Collecting nothing identifying is the strongest privacy guarantee there is. Keys that do not exist cannot leak: the deploy trust accepts only this repository, by immutable ID, from the `production` environment, which only accepts `main`, and even then the deploy role can only start one stack.

**Trade-off.** Without accounts, the session ID is the only credential; it is 128 random bits, never logged in full, and never used as an export file name. Details: [security](docs/ARCHITECTURE.md#security), [CI/CD](docs/ARCHITECTURE.md#cicd), [ADR: single origin](docs/adr/cloudfront-single-domain-csp.md), [ADR: keyless deploys](docs/adr/keyless-oidc-role-split.md), [ADR: anonymous by design](docs/adr/anonymous-by-design.md).

## HIPAA: what changes for real health data

**Framing.** This demo stores **no identifiers and only synthetic answers**: no name, email or IP address is collected, and the answers come from whoever tries the quiz. HIPAA does not apply to it, and no Business Associate Agreement (BAA) is signed on this account. What follows is exactly what a deployment that handles real protected health information (PHI) would need, mapped to AWS features and to the Security Rule (45 CFR Part 164). The AWS and HHS facts come from the research notes and the sources linked below; **This is not legal advice.**

### Safeguards

"Implemented" means it is in this repository today. "Would add" means a real PHI deployment needs it.

| Safeguard | Rule | AWS feature | Status |
|---|---|---|---|
| Business associate contract | 45 CFR 164.308(b)(3) | The AWS BAA, accepted and managed in [AWS Artifact](https://docs.aws.amazon.com/artifact/latest/ug/what-is-aws-artifact.html) (free). Per HHS, a cloud provider is a business associate even if it holds only encrypted ePHI. | Would add. Do not accept a BAA on an account that holds no real PHI. |
| Use only eligible services for PHI | 164.308(b) | Every AWS service in this stack (Lambda, API Gateway, DynamoDB, S3, CloudFront, KMS, CloudWatch and Logs, SQS, SNS, X-Ray, CloudFormation) was on the [AWS HIPAA Eligible Services Reference](https://aws.amazon.com/compliance/hipaa-eligible-services-reference/) when checked on 18 Dec 2026. AWS says there is no "HIPAA certification" of a provider; eligibility is per service. | Implemented as a design property; re-check the list before go-live. Not on the list: Cloudflare (DNS only, no traffic passes through it) and GitHub Actions (builds code, handles no data). |
| Encryption at rest | 164.312(a)(2)(iv), addressable | KMS. DynamoDB and the export bucket use a customer-managed key with a restrictive policy ([ADR: customer-managed key](docs/adr/customer-managed-kms-key.md)). | Implemented |
| Encryption in transit | 164.312(e)(1), (e)(2)(ii) | CloudFront redirects HTTP to HTTPS and enforces TLS 1.2 or newer on the custom domain; CloudFront reaches the API over HTTPS only; both S3 buckets refuse plain HTTP. | Implemented (`infra/template.yaml`) |
| Access control, least-privilege IAM | 164.312(a)(1), (a)(2)(i), 164.308(a)(4) | One execution role per function: the API role may only `GetItem`, `PutItem` and `ConditionCheckItem` on the one table and use the key through DynamoDB; the exporter role may only read the stream, write under `responses/`, use the key through S3 and send to its queue. The deploy path is split in two roles ([ADR: keyless deploys](docs/adr/keyless-oidc-role-split.md)). | Implemented. Unique user identity per person (Amazon Cognito) would be added with accounts. |
| Audit controls | 164.312(b), 164.308(a)(1)(ii)(D) | AWS CloudTrail. Trails do **not** record data events (item-level DynamoDB and S3 object access) unless you turn them on, and they cost extra. Review the logs regularly. | Would add |
| Backup and recovery | 164.308(a)(7)(ii)(A) and (B), 164.312(c)(1) | DynamoDB point-in-time recovery (35 days) is on. AWS Backup (also eligible) adds scheduled and cross-account or cross-region copies. A tested restore is part of a disaster-recovery plan. | PITR implemented; AWS Backup and a restore drill would be added |
| Private network paths | supports 164.312(e)(1) | AWS PrivateLink interface endpoints keep calls to DynamoDB off the public internet (this requires putting the functions in a VPC, which has cost and design implications). | Would add, if the risk analysis calls for it |
| Log hygiene | 164.312(b), 164.502(b) | Logs hold the request ID, method, route pattern, status, duration, error code and an 8-character hash of the session ID; never the path, the query, the body, or an answer. API Gateway access logs omit the path and the client IP. `TestLogsHoldNoPersonalData` checks it. CloudWatch Logs data protection policies would add masking of PHI-type identifiers as a second line. | Implemented and tested; masking policy would be added |
| Minimum necessary | 164.502(b) | The API returns only the one session the caller's ID names; there is no list or search endpoint; the exporter writes only the completed response. | Implemented in the API shape; field-level projections would be added for a richer record |
| Retention and deletion | 164.316(b)(2)(i) covers documentation and policies (6 years) only; it does not set medical-record retention, which comes from other law. | DynamoDB TTL plus a service-side expiry check; an S3 lifecycle rule on the export bucket. | Implemented for this demo's 30-day promise; a real retention period must come from the legal and clinical requirements |
| Risk analysis and risk management | 164.308(a)(1)(ii)(A) and (B) | No AWS feature replaces it. It is an organisational duty, as are workforce training and policies. HHS also notes that encryption alone does not secure confidentiality, integrity and availability. | Organisational duty |

### Known PHI pitfalls in serverless systems

1. **PHI in logs.** Lambda writes anything printed to CloudWatch Logs. Log IDs, never bodies or answers. Done here, with a test.
2. **PHI in URLs.** Query strings and paths end up in access logs and browser history ([CWE-598](https://cwe.mitre.org/data/definitions/598.html)). In this demo the session ID is in the URL path. It is an opaque random token that carries no PHI, and logs omit paths, but a real system would put identity in an authorization header after sign-in and keep the path to opaque resource IDs.
3. **Analytics and tracking scripts.** HHS OCR's bulletin on online tracking technologies treats data collected on patient-facing pages as PHI. HHS states that a US district court vacated a portion of that guidance on 20 June 2024 (AHA v. Becerra); the scope is something to confirm with counsel. This site has no analytics and no third-party scripts, and the CSP enforces that.
4. **Error trackers.** Stack traces and request context can carry answers. Whether a given vendor signs a BAA must be checked; the safer design sends no request bodies to any tracker and keeps error reporting in CloudWatch.
5. **Non-eligible services in the PHI path.** PHI belongs only in eligible services, and exclusions exist inside eligible services too (for example CloudFront Embedded Points of Presence). Check each new service against the list before it touches an answer.
6. **Treating encryption as compliance.** It is one safeguard of many.
7. **Audit data events off by default.** See audit controls above.

Sources: [AWS HIPAA compliance FAQ](https://aws.amazon.com/compliance/hipaa-compliance/), [AWS HIPAA Eligible Services Reference](https://aws.amazon.com/compliance/hipaa-eligible-services-reference/), [HHS guidance on HIPAA and cloud computing](https://www.hhs.gov/hipaa/for-professionals/special-topics/health-information-technology/cloud-computing/index.html), [HHS online tracking technologies bulletin](https://www.hhs.gov/hipaa/for-professionals/privacy/guidance/hipaa-online-tracking/index.html), [45 CFR 164.308](https://www.ecfr.gov/current/title-45/section-164.308), [164.312](https://www.ecfr.gov/current/title-45/section-164.312), [164.316](https://www.ecfr.gov/current/title-45/section-164.316), [164.502](https://www.ecfr.gov/current/title-45/section-164.502).

## Limits

- **The score is not validated.** It has not been tested against injury, illness or performance, and neither have the composite scores in the literature. It is a structured way to reflect on habits, not a measurement. Equal weights, the 80/60/40 band edges and the answer points are design choices; the evidence supports the direction of an item, not a numeric value.
- **Anonymous means no week-to-week comparison.** Sessions are not linked to a person, so a result cannot be compared with an earlier one as the same individual. Comparisons across people hold, because everyone answers three scored questions per area.
- **"Deleted after 30 days" holds in the sense that matters.** A session cannot be read after 30 days (the code enforces it), and DynamoDB removes it within days after that. Point-in-time recovery keeps a restorable copy for up to 35 days; a deployment with a strict deletion promise would shorten or disable it ([ADR: 30-day retention](docs/adr/retention-ttl-and-service-side-expiry.md)).
- **The exporter is a file drop, not a record-system integration.** Nothing reads the bucket, and the pipeline's role deliberately cannot, so the smoke test does not check exports.
- **Performance is partly measured.** The function's warm time and cold path are measured; end-to-end latency under load is not, and the cold-path figures are one sample per size.
- **The mobile app has no automated tests and no store build.** It shares the contract and the client with the web app, was checked by type checking and bundling, locally (CI does not build it), and runs in Expo Go; the path to signed builds is in [the mobile app](#the-mobile-app).
- **Automated accessibility checks are not a full audit.** The screens are checked with axe against WCAG 2.2 A and AA on phone and desktop sizes, and keyboard-only use has an end-to-end test; testing with assistive technology has not been done.
- **One region, no firewall in front of CloudFront.** Everything else described here is deployed code.

## Evolution path

1. **Accounts that claim an anonymous session.** Amazon Cognito and the HTTP API's JWT authorizer. A signed-in user claims an existing session ID, which then belongs to an identity, and the ID stops being the only credential. This also opens week-to-week use.
2. **An adapter to a real record system.** The exporter's event would feed an adapter behind an interface: a FHIR API, HL7 v2 messaging or a vendor API, whichever the record system offers. The mapping already exists; only the sink changes.
3. **Lab results in.** The same pattern in the other direction: an adapter that turns lab results (typically HL7 v2 or FHIR Observations) into inputs the engine can use.
4. **Comparable results over time.** Once accounts exist: anchor items asked every time, comparison on shared questions only, a stable deep-dive per person, or item response theory to put different questions on one scale, in order of effort.
5. **Multi-region and a firewall.** DynamoDB global tables behind the same CloudFront distribution if availability demands it, and a WAF at the one entry point the single-origin design provides.

## How this was built

I set the direction, made the decisions and reviewed the work. The research and the implementation ran through the development pipeline in my home lab: AI agents working to my specifications, with reviews and tests at each step, and my own checks on the Docker stack, the integration tests and the live site. The decisions are recorded in [`docs/adr/`](docs/adr/README.md), and the order in which things happened, including the dead ends and the four problems of the first deploy, is in [`docs/JOURNEY.md`](docs/JOURNEY.md).
