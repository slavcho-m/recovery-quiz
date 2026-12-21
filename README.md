# Recovery Quiz

A short web quiz about sleep, training, wellbeing and stress. Twelve adaptive questions end in a 0-100 recovery score, a score for each of the four areas, and two or three suggestions, each showing the answers that triggered it. The backend is Go on AWS Lambda, fully serverless, defined as code and deployed by a keyless pipeline. It is a take-home project built as a small version of an intake-questionnaire product: the quiz is the vehicle, and the interesting parts are the server-side correctness, reproducibility, resilience and the reasoning behind each choice.

- Live: <https://quiz.mickovski.com>
- Rundown page (a walk through how it works): <https://quiz.mickovski.com/rundown>
- How it came to be: [`docs/JOURNEY.md`](docs/JOURNEY.md). Decisions: [`docs/adr/`](docs/adr/README.md). Evidence behind the suggestions: [`docs/evidence.md`](docs/evidence.md).

> This quiz is for general information and self-reflection only. It is not medical advice and does not diagnose, treat or prevent any condition.

## Contents

1. [At a glance](#1-at-a-glance)
2. [Run it locally](#2-run-it-locally)
3. [Architecture](#3-architecture)
4. [How the quiz works](#4-how-the-quiz-works)
5. [API](#5-api)
6. [Resilience](#6-resilience)
7. [Storage choice](#7-storage-choice)
8. [HIPAA: what changes for real health data](#8-hipaa-what-changes-for-real-health-data)
9. [Scalability and predictions](#9-scalability-and-predictions)
10. [Security and privacy](#10-security-and-privacy)
11. [CI/CD](#11-cicd)
12. [Question design and evidence](#12-question-design-and-evidence)
13. [Limits and unfinished parts](#13-limits-and-unfinished-parts)
14. [Evolution path](#14-evolution-path)
15. [How this was built](#15-how-this-was-built)

Section 15 is also linked as `#15-evolution-path` from the ADRs; see the note under [section 14](#14-evolution-path).

## 1. At a glance

Each line below can be checked in the code.

- **Go on Lambda, one function with an internal router.** `backend/cmd/api` runs as a Lambda (`provided.al2023`, arm64, 128 MB, measured) behind an API Gateway HTTP API, and as a plain HTTP server locally, from the same handler ([ADR: one Lambda, internal router](docs/adr/one-lambda-internal-router.md)).
- **Fully serverless.** CloudFront, S3, API Gateway, Lambda, DynamoDB, KMS, SQS, SNS. Nothing runs, and nothing bills for compute, while nobody uses it. `infra/template.yaml`.
- **Exactly 12 questions for everyone, with a proof.** The content validator proves that every path through the questionnaire is 12 long, without enumerating the paths ([ADR: exactly 12 questions](docs/adr/exactly-12-adaptive-questions.md)). Run `make validate`. 1,296 distinct question sets exist, and a test runs every one.
- **Exact, reproducible scoring.** Integer points, exact fractions (`math/big`), one half-up rounding per displayed number. Every result stores the questionnaire and scoring versions and a per-question breakdown ([ADR: exact arithmetic](docs/adr/exact-arithmetic.md)).
- **FHIR R4 at the boundary, plus an exporter.** The questionnaire is served as a FHIR Questionnaire, a finished quiz downloads as a QuestionnaireResponse, and an exporter Lambda writes each completed session to an encrypted S3 bucket through DynamoDB Streams, with retries and a dead-letter queue ([ADR: FHIR at the boundaries](docs/adr/fhir-at-the-boundaries-and-exporter.md)). The official HL7 validator checks the golden FHIR files in CI.
- **Resilient by construction.** Refresh resumes from the server, identical writes are no-ops, stale writes get a 409 with the current state, session start is idempotent through a DynamoDB transaction ([section 6](#6-resilience)).
- **Two clients, one contract.** The web app and a React Native (Expo) app in `mobile/` both talk to the API through the same typed client, generated from `api/openapi.yaml`.
- **Keyless CI/CD.** GitHub authenticates to AWS with short-lived OIDC tokens; no AWS keys exist in GitHub. Deploys are limited to the `production` environment, which only accepts `main` ([ADR: keyless deploys](docs/adr/keyless-oidc-role-split.md)).
- **Accessibility tested.** The start, question, result and expired screens are checked with axe against the WCAG 2.0, 2.1 and 2.2 A and AA rules, on a phone-size and a desktop-size viewport (`web/e2e/helpers.ts`, `web/e2e/quiz.spec.ts`). Automated checks find only part of the possible problems; this is a floor, not a conformance claim.
- **Private by design.** No name, email, IP address or other identifier is collected. No third-party scripts, fonts or analytics; the content security policy allows only the site's own origin.
- **Encrypted with a customer-managed key.** The sessions table and the export bucket use one KMS key that can be used only through DynamoDB and S3 ([ADR: customer-managed key](docs/adr/customer-managed-kms-key.md)).

## 2. Run it locally

### Prerequisites

| Tool | Version | Needed for |
|---|---|---|
| Go | 1.26 (`backend/go.mod`) | the API, the Go tests, the content validator |
| Node.js with npm | 22 or newer | the web app, the API client, the mobile app |
| Docker | any recent | `make dev`, `make up` and the integration tests (`make dev-memory` runs without it) |
| GNU Make | any | optional: every step below also has a command without Make |

No AWS account is needed.

### Setup, once after cloning

Setup checks the tools above, names any that are missing, and installs every dependency: the Go modules, the npm workspace (web app and API client) and the mobile app.

| Platform | With Make | Without Make |
|---|---|---|
| macOS, Linux | `make setup` | `sh scripts/setup.sh` |
| Windows | `make setup` | `scripts\setup.cmd` |

### (a) Everything with one command

DynamoDB Local (in Docker, with the table and its TTL), the API on it, and the web dev server, in one terminal. Ctrl+C stops all of it.

| With Make | Without Make |
|---|---|
| `make dev` | `npm run dev` |

The web dev server prints its address (Vite's default is <http://localhost:5173>). It forwards `/v1` and `/healthz` to the API on port 8642, which is what CloudFront does in production, so the browser sees one origin. If port 8642 is taken on your machine, set the environment variable `ADDR` (for example `:9000`) before starting.

### (b) Without Docker

The same, but the API keeps sessions in memory (lost on restart) instead of in DynamoDB Local.

| With Make | Without Make |
|---|---|
| `make dev-memory` | `npm run dev:memory` |

### (c) The API from its Docker image

1. Start DynamoDB Local, create the table (with TTL) and run the API from the Docker image.

   ```sh
   make up
   ```

   Without Make: `docker compose up --build`.

   The API answers on <http://localhost:8642>. The table is in memory and is gone when the containers stop.

2. Optionally, start the web dev server against it in a second terminal.

   ```sh
   npm run dev -w @rq/web
   ```

3. Stop everything.

   ```sh
   make down
   ```

   Without Make: `docker compose down`.

### (d) Tests

Every command runs from the repository root. `go -C backend` runs Go in the `backend/` module without changing directory, so the same line works in every shell.

| Test | With Make | Without Make |
|---|---|---|
| Go unit tests: domain, service, HTTP contract, DynamoDB adapter against a fake, exporter | `make test` | `go -C backend test ./...` |
| Integration tests against the real DynamoDB engine (the transaction and the conditional write). Needs Docker; starts and stops DynamoDB Local itself, and each test creates and deletes its own table | `make test-integration` | `npm run test:integration` |
| Web unit tests (Vitest, for the web app and the API client) | `npm test` | `npm test` |
| Browser end-to-end and accessibility tests (Playwright with axe). They start their own API on port 8090 and their own web server on 4173 | `npm run e2e -w @rq/web` | `npm run e2e -w @rq/web` |

The end-to-end tests need the browser once:

```sh
npx playwright install chromium
```

Optional checks:

| Check | With Make | Without Make |
|---|---|---|
| Go formatting and vet | `make lint` | `gofmt -l backend` (must print nothing), then `go -C backend vet ./...` |
| A 20-second fuzz run of the answer validator | `make fuzz` | `go -C backend test -run "^$" -fuzz FuzzApply -fuzztime 20s ./internal/questionnaire/` |
| TypeScript types and lint | `npm run typecheck`, `npm run lint` | `npm run typecheck`, `npm run lint` |

### (e) The content validator

The validator checks the real questionnaire and scoring files: structure, references, scoring consistency, and the path-length proof ([section 4](#4-how-the-quiz-works)). The service refuses to start on content that fails it.

| Files | With Make | Without Make |
|---|---|---|
| The real questionnaire and scoring | `make validate` | `go -C backend run ./cmd/validate -questionnaire content/questionnaire.v1.json -scoring content/scoring.v1.json` |
| The small synthetic fixtures the tests use | `make validate-fixtures` | `go -C backend run ./cmd/validate -questionnaire internal/questionnaire/testdata/fixture.questionnaire.json -scoring internal/scoring/testdata/fixture.scoring.json` |

### (f) The mobile app (Expo)

The app talks to the live API (`API_BASE_URL` in `mobile/src/config.ts`) and uses the same `packages/api-client` as the web app. You need the latest Expo Go on your phone.

1. Start the Expo dev server, then scan the QR code with Expo Go. `mobile/` is its own npm project, outside the workspace; `make setup` has already installed it.

   ```sh
   cd mobile
   npx expo start
   ```

   If the phone is not on the same network as the computer, use a tunnel instead (it asks once to install `@expo/ngrok`):

   ```sh
   npx expo start --tunnel ngrok
   ```

## 3. Architecture

### The deployed system

```mermaid
flowchart LR
    B[Browser] -->|HTTPS| CF[CloudFront<br/>quiz.mickovski.com<br/>security headers + CSP]
    P[Phone: Expo app] -->|HTTPS, /v1/* only| CF
    CF -->|default: the site| S3W[(S3 web bucket<br/>private, via OAC)]
    CF -->|/v1/* and /healthz| API[API Gateway<br/>HTTP API<br/>throttling]
    API --> L[Lambda: API<br/>Go, arm64]
    L -->|conditional writes,<br/>transactions| DDB[(DynamoDB<br/>sessions table)]
    KMS{{KMS<br/>customer-managed key}} -.encrypts.-> DDB
    DDB -->|Streams: completed<br/>sessions only| X[Lambda: FHIR exporter<br/>Go, arm64]
    X -->|QuestionnaireResponse| S3E[(S3 export bucket<br/>SSE-KMS, 30-day expiry)]
    KMS -.encrypts.-> S3E
    X -.->|failed after retries| DLQ[[SQS dead-letter queue]]
    ALM[CloudWatch alarms<br/>5xx, errors, throttles,<br/>DLQ not empty] --> SNS[SNS topic] --> MAIL[Email]
    L -.-> ALM
    X -.-> ALM
    DLQ -.-> ALM
```

The browser talks to one origin, and the mobile app calls the same address for `/v1/*`. CloudFront serves the static site from a private bucket and forwards `/v1/*` and `/healthz` to the HTTP API, so there is no CORS ([ADR: single origin](docs/adr/cloudfront-single-domain-csp.md)). Logs go to CloudWatch with 14-day retention. Both functions have X-Ray tracing on.

### Answering one question

This is the `PUT /v1/sessions/{id}/answers/{linkId}` path, including the conditional write and the 409 and idempotent paths.

```mermaid
sequenceDiagram
    participant B as Browser
    participant L as Lambda (API)
    participant D as DynamoDB
    B->>L: PUT answer, expectedVersion n
    L->>D: GetItem (strongly consistent)
    D-->>L: session item (version v)
    alt not found or malformed ID
        L-->>B: 404 session_not_found
    else expired
        L-->>B: 410 session_expired
    else already completed
        L-->>B: 409 session_completed
    else same answer already stored
        Note over L: nothing to write, version stays v
        L-->>B: 200 current state (idempotent)
    else v is not n
        L-->>B: 409 version_conflict + current state
    else answer invalid or question not enabled
        L-->>B: 422 or 404 problem document
    else valid
        L->>D: PutItem if version = n (whole item, version n+1)
        alt condition fails: another write won the race
            D-->>L: ConditionalCheckFailed
            L->>D: GetItem
            L-->>B: 409 version_conflict + current state
        else written
            L-->>B: 200 new state (next question, version n+1)
        end
    end
```

Order of the checks: `backend/internal/session/service.go` (`Answer`), with the conditional write in `backend/internal/store/dynamo/dynamo.go` (`Update`). The identical-answer check deliberately comes before the version check: if the first request succeeded and its response was lost, the retry still carries the old version, and it must get the saved state back, not a conflict.

### Code layout: ports and adapters

```text
backend/
  content/                   the questionnaire and scoring JSON, embedded in the binary; Load validates them
  internal/
    questionnaire/           domain: model, validator, flow engine (no project imports)
    scoring/                 domain: exact scoring, suggestions (imports questionnaire only)
    session/                 application: the service, and the ports it needs (Repository, Clock, IDs)
    httpapi/                 adapter: routes, errors (RFC 9457), logging, security headers
    fhir/                    adapter: maps the questionnaire and a session to FHIR R4
    store/memory/            adapter: Repository in memory (local, tests)
    store/dynamo/            adapter: Repository on DynamoDB (the only place the DynamoDB SDK is used)
  cmd/
    api/                     the Lambda and local server
    exporter/                the FHIR exporter Lambda
    validate/                the content validator CLI
    smoke/                   the post-deploy smoke test
web/                         React 19 + Vite web app; e2e/ holds Playwright tests
mobile/                      React Native (Expo) app; a standalone npm project, outside the workspace
packages/api-client/         typed client generated from api/openapi.yaml
api/openapi.yaml             the API contract
infra/                       template.yaml (the stack), bootstrap.yaml (CI trust and roles, deployed once)
docs/                        journey, ADRs, evidence key
```

The dependency rule: dependencies point inwards. `questionnaire` imports nothing from the project; `scoring` imports `questionnaire`; `session` imports both and defines the interfaces it needs; the adapters (`httpapi`, `fhir`, `store/*`) import the domain and application packages, never the other way round. The service knows `Repository`, not DynamoDB: the DynamoDB SDK appears only in `internal/store/dynamo`, plus the Lambda and S3 clients in `cmd/`. The same service runs on the memory store in unit tests and on DynamoDB in production.

## 4. How the quiz works

### The flow

Four **openers**, one per domain (sleep, training, wellbeing, stress), give a quick check across all areas. Then each domain gets a **deep-dive of exactly two follow-up questions**, chosen by the answers, with the **weakest domain first**; one domain is finished before the next starts. The ranking uses the opener answers only, so the questions already planned never reshuffle while the user answers follow-ups. Ties keep the questionnaire's domain order (sleep, training, wellbeing, stress). Every question is scored 0-4.

The bank has 33 items: 4 openers and 29 follow-ups. Each domain has 6 possible question sequences, so there are 6^4 = 1,296 distinct sets of questions. `TestEveryCombinationOfQuestionsIsTwelveAndScores` (`backend/content/property_test.go`) runs every combination through the real engine.

### Exactly 12 for everyone, and how the validator proves it

A fixed length keeps scores fair: everyone answers exactly three scored questions per domain. It is guaranteed by the validator (`backend/internal/questionnaire/validate.go`), not by hope:

1. **Same-domain conditions.** A follow-up may only read answers of its own domain (error code `cross_domain_condition`). Conditions may only point at earlier items, so cycles cannot be written down. So what a domain asks depends on that domain's answers alone.
2. **Per-domain enumeration.** Because domains are independent, the validator does not walk millions of combined paths. It walks every answer path of one domain at a time, using the same planning code a live session uses (`planDomain`), which is a few hundred paths per domain.
3. **Guaranteed depth.** If any path of any domain ends with fewer than two follow-ups, validation fails with `dead_end`; `followUps.perDomain` caps it at two. The questionnaire declares `pathBounds` 12 and 12, which must equal `4 + 2 x 4`.

Adding a question that would create a dead end is rejected before it ships.

### Editing and pruning

Users can go back and change an answer. The server re-plans the path from the new answers. Answers to questions that become disabled are dropped, which is how FHIR defines it, and the dropped answers do not appear in the FHIR output. An answered follow-up stays in place unless an earlier edit disables it ("pinning"). `TestEditPrunesAnswersAndChangesThePath` and `TestPrunedAnswersNeverAppear` cover this.

### Scoring

- **Normalisation.** A domain score is `100 x points / maximum points` over the scored questions that were asked: three questions, 12 points at most. Nobody scores higher or lower by being asked more or fewer questions.
- **Equal weights, and why.** The overall score is the mean of the four domain scores with equal weights. No published study defines how to weight sleep, training, wellbeing and stress into one score, and the composite scores of commercial wearables do not publish theirs; research instruments such as the Hooper Index use equal weights. The weights are data (`weights` in `scoring.v1.json`), so changing them is a new scoring version. This is a design choice, not an evidence-derived formula ([ADR: equal domain weights](docs/adr/equal-domain-weights.md)).
- **Exact arithmetic, one rounding.** Points are integers; domain scores are exact fractions (`math/big.Rat`); the overall score is computed from the exact domain values, not from rounded ones. Each displayed number is rounded once, half up. The same answers give the same result on any machine ([ADR: exact arithmetic](docs/adr/exact-arithmetic.md)).
- **Bands** (on the rounded overall score): 80 and above "Well recovered", 60 to 79 "Mostly recovered", 40 to 59 "Under-recovered", below 40 "Recovery needs attention". The edges are design choices.
- **Versions stored.** Every session records the questionnaire URL and version and the scoring version it started on, and a finished result stores them again with the per-question breakdown, so it can be re-scored and audited.

### Suggestions

- **One grammar.** Suggestion rules use the same condition grammar and the same evaluator as the questionnaire's branching, so there is one set of semantics and one set of tests. There are 33 rules (one per question) and 4 "maintain" rules (one per domain).
- **Selection** (`backend/internal/scoring/suggest.go`): triggered rules are ordered by the weakness of their domain (weakest first, ties in domain order), then by priority, then by rule ID, so the order never depends on file order. The top three are kept, **at most two from one domain**. If fewer than two rules fired, maintain rules fill the gap, one per domain, weakest first.
- **Traceable.** Each suggestion carries `triggeredBy`: the questions and answers that fired it. It also carries `evidence`: reference keys explained in [`docs/evidence.md`](docs/evidence.md). The result screen shows "Because you answered: ...".

## 5. API

The contract is [`api/openapi.yaml`](api/openapi.yaml) (OpenAPI 3.1). The typed API client in `packages/api-client` is generated from it and used by both the web and the mobile app; CI fails if the generated types drift. A contract test, `backend/internal/httpapi/harness_test.go`, validates every response the server produces in any HTTP test against the spec (`kin-openapi`).

| Method and path | What it does | Success |
|---|---|---|
| `POST /v1/sessions` | Start a session. Optional `Idempotency-Key` header. | 201 state |
| `GET /v1/sessions/{id}` | Current state, including the next question. This is how a refresh resumes. | 200 |
| `PUT /v1/sessions/{id}/answers/{linkId}` | Answer or edit a question. Body: `answer` and `expectedVersion`. | 200 state |
| `POST /v1/sessions/{id}/complete` | Score and freeze the result. Body: `expectedVersion`. Repeating it returns the same result. | 200 result |
| `GET /v1/sessions/{id}/result` | The frozen result. | 200 |
| `GET /v1/sessions/{id}/fhir` | The completed session as a FHIR QuestionnaireResponse, as a download. | 200 |
| `GET /v1/questionnaire` | The definition as a FHIR R4 Questionnaire. | 200 |
| `GET /healthz` | Liveness. | 200 |

**Error model.** Every error is an RFC 9457 problem document (`type`, `title`, `status`, `detail`) plus a stable `code` that clients branch on. A `409 version_conflict` also carries the session's current `state`, so the client can recover without another request. Internal errors return a generic message and never leak details (`TestInternalErrorsLeakNothing`).

| Status | Codes |
|---|---|
| 400 | `invalid_request`, `invalid_idempotency_key` |
| 404 | `session_not_found`, `unknown_question`, `not_found` |
| 405 | `method_not_allowed` |
| 409 | `version_conflict`, `session_completed`, `session_incomplete` |
| 410 | `session_expired` |
| 413 | `payload_too_large` (bodies are capped at 8 KiB) |
| 415 | `unsupported_media_type` |
| 422 | `invalid_answer`, `question_not_enabled` |
| 500 | `internal_error` |

**Idempotency.**

- `POST /v1/sessions` with an `Idempotency-Key` (8 to 64 characters: letters, digits, `-`, `_`) creates the session and the key record in one DynamoDB `TransactWriteItems` call. A repeat returns the first session with `Idempotent-Replayed: true` ([ADR: idempotent start](docs/adr/idempotent-start-transact-write.md)). The key is remembered for 24 hours.
- `PUT` of an answer identical to the stored one is a no-op: nothing is written and the version does not change.
- Every write carries `expectedVersion`; a different answer with a stale version gets `409`. The write is a conditional `PutItem` (`version = expected`), so two racing writes cannot both win.
- `POST .../complete` on a completed session returns the stored result.

An unknown route returns the same problem-document shape (`TestUnknownAddressAndMethods`).

## 6. Resilience

The brief names three situations. Each maps to a mechanism and to the tests that prove it.

| Requirement | Mechanism | Tests |
|---|---|---|
| **Refresh** | The server is the source of truth. The browser keeps only the session ID (`localStorage`, key `rq.sessionId`; the mobile app keeps it in AsyncStorage under the same key, so it resumes the same way after the app is closed). On load, `GET /v1/sessions/{id}` returns the state and the next question, and the app offers "Pick up where you left off?". An expired session (410) clears the stored ID and shows a calm message. | `web/e2e/quiz.spec.ts` ("a refresh mid-quiz offers to resume on the same question"); `web/src/App.test.tsx` ("a stored session shows Resume...", "a 410 shows the expiry screen and clears storage"); `backend/internal/session/service_test.go` `TestStartAndResume`; `backend/internal/httpapi/api_test.go` `TestGetAndNotFound`, `TestExpired` |
| **Double submit: double click** | The option locks while its request is in flight, so a second tap sends nothing. | `web/e2e/quiz.spec.ts` ("a double click on an option saves once"); `web/src/App.test.tsx` ("a double tap sends one request") |
| **Double submit: retry after a lost response** | An identical answer is a no-op that returns the current state, checked before the version, so the retry is not a conflict. | `service_test.go` `TestIdenticalAnswerIsANoOp`, `TestRetryOfALostAnswerResponseIsNotAConflict`; `api_test.go` `TestAnswerSameValueTwiceKeepsTheVersion`; `flow_test.go` `TestRetryOfALostAnswerResponseThroughTheAPI` |
| **Double submit: two writers (two tabs)** | Every write carries `expectedVersion`; the store writes with the condition `version = expected`. The loser gets `409` with the current state and the web app adopts it silently. | `service_test.go` `TestVersionConflictReturnsTheCurrentState`; `api_test.go` `TestVersionConflictCarriesTheState`; `store/dynamo/integration_test.go` `TestIntegrationConditionalUpdateConflict` (real DynamoDB engine); `web/src/App.test.tsx` ("a 409 silently adopts the returned state") |
| **Double submit: double start** | `Idempotency-Key` plus a DynamoDB transaction: the session and key are written together or not at all, and a parallel request with the same key replays the first session. | `api_test.go` `TestStartIdempotencyKey`; `service_test.go` `TestStartReplay`; `store/dynamo/dynamo_test.go` `TestCreateWithKeyIsOneTransaction`, `TestCreateReplaysWhenTheKeyWasUsed`; `store/dynamo/integration_test.go` `TestIntegrationIdempotentCreateUnderConcurrency` |
| **Double submit: double complete** | Completing a completed session returns the frozen result. | `service_test.go` `TestCompleteIsIdempotentAndFreezesTheResult`; `api_test.go` `TestCompleteAndResult` |
| **Invalid input** | Strict body decoding: JSON content type, 8 KiB cap, no unknown fields, one object only. Answers are validated against the question (known question, enabled, a real option). A session ID that cannot have been issued gets the same 404 as an unknown one. | `api_test.go` `TestAnswerProblems` (about 15 malformed and invalid bodies, each with its status and code); `questionnaire/answer_test.go` `TestValidateAnswerErrorCodes`; `questionnaire/fuzz_test.go` `FuzzApply` (`make fuzz`); `TestInvalidIdempotencyKey` |
| **Network failure** | The API client retries only network errors, timeouts and 502/503/504, at most twice; the web app keeps the selection and offers Retry. Retries are safe because writes are idempotent. | `packages/api-client/src/client.test.ts`; `web/src/App.test.tsx` ("offline keeps the selection and Retry recovers") |
| **Live deployment** | After every deploy a smoke test walks a whole quiz through the public path. | `backend/cmd/smoke` and its tests; the `deploy` job in `.github/workflows/ci-cd.yml` |

## 7. Storage choice

**Why DynamoDB.** The data is one small, self-contained record per session (at most 12 answers, a frozen result, timestamps), read and written whole by one client at a time. The needs are: no accepted answer ever lost, safe concurrent writes, automatic expiry, no standing cost, no connection management from short-lived functions. DynamoDB gives all of them directly: conditional writes for concurrency and idempotency, transactions for the start, TTL for expiry, on-demand billing so idle is free, and an HTTP API so a function needs no connection pool or VPC.

**Why not PostgreSQL on RDS for this shape.** A relational database would add a VPC, connection pooling for functions that start and stop (a proxy or similar), and a cost while nobody uses the service, in exchange for joins and ad-hoc queries that an anonymous quiz does not need. That trade changes when the product needs relational queries across patients, which is the point at which an EMR-side store is the right place for them anyway ([ADR: one item, optimistic locking](docs/adr/dynamodb-single-item-optimistic-locking.md)).

**The model.** One table, partition key `pk`. Two kinds of item: `SESSION#<id>` (the session) and `IDEMP#<key>` (an idempotency key pointing at its session, 24-hour life). A session write is a conditional `PutItem` of the whole item with the condition `version = expected`. Reads are strongly consistent.

**Expiry.** A session lives 30 days after its last write; every write extends it. The item carries a `ttl` attribute, so DynamoDB deletes it eventually. DynamoDB TTL is lazy and an expired item can stay readable for days, so the service checks expiry itself and answers `410 session_expired` ([ADR: 30-day retention](docs/adr/retention-ttl-and-service-side-expiry.md)).

**Recovery.** Point-in-time recovery is on (restore to any second of the last 35 days) and the table has deletion protection and a `Retain` policy. See [section 13](#13-limits-and-unfinished-parts) for how PITR interacts with the 30-day promise.

**Encryption.** The table is encrypted with the customer-managed key ([ADR: customer-managed key](docs/adr/customer-managed-kms-key.md)): its policy lets the account use it only through DynamoDB (or S3 for the export bucket), it rotates yearly, and it is retained if the stack is deleted.

## 8. HIPAA: what changes for real health data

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

## 9. Scalability and predictions

The predictions below are calculations from stated assumptions. They are not load-test results. The number that drives them, the average time a request spends in the function, is taken as 50 ms: a deliberately pessimistic figure, about ten times the measured warm average (see [Function size](#function-size)), so the concurrency figures are upper estimates.

### Load model

One quiz is about **14 requests**: 1 start, 12 answers, 1 complete (a resume or the FHIR download adds a request). Every one of them writes to DynamoDB.

Little's law gives the number of requests in flight: `concurrency = arrival rate x time in the function`. With an assumed average of **50 ms** per request:

| Scenario | Sessions | Requests per second (average in the window) | Concurrent executions (50 ms each) |
|---|---|---|---|
| Review of the demo | 100 in an hour | 0.4 | about 0.02 |
| Steady use | 1,000 a day | 0.16 | about 0.01 |
| Busy hour | 1,000 in an hour | 3.9 | about 0.2 |
| Campaign spike | 10,000 in 10 minutes | 233 | about 12 |

Real arrivals are burstier than an average over the window, so treat these as lower bounds; the first three have enormous headroom.

### Where it breaks first

The architecture does not break first; an account quota does. **The new-account Lambda concurrency cap of 10 was confirmed on this account.** The campaign-spike scenario needs about 12, so it **would throttle**. The mitigation is a **quota increase to 1,000, with no code change**. The cap is deliberately not raised for the demo ([ADR: concurrency cap](docs/adr/not-raising-the-lambda-concurrency-cap.md)); the stack alarms on the function's `Throttles` metric.

A second limit sits in front of it, and is worth stating plainly: the HTTP API throttles at **50 requests per second with a burst of 100** (`ThrottlingRateLimit` and `ThrottlingBurstLimit` in `infra/template.yaml`), as abuse protection. The route is a single catch-all, so the limit applies to all traffic, and the spike scenario (233 requests per second) would reach it before it reaches the Lambda cap. Raising it is also configuration (two numbers in the template), not Go code. Both limits would have to be raised for a real campaign.

### The other parts

- **DynamoDB.** On-demand, so there is no capacity to size. Keys are random 128-bit IDs, so load spreads evenly across partitions. A partition serves up to 1,000 write units and 3,000 read units per second ([AWS documentation](https://docs.aws.amazon.com/amazondynamodb/latest/developerguide/bp-partition-key-design.html)); the spike is about 230 write requests a second, roughly 530 write units a second at the sizes assumed below, which would fit even on one partition.
- **Cold starts.** Each new concurrent instance starts once. The Go binary is static and small, on arm64 `provided.al2023`, the supported route for Go on Lambda. Measured at about 260 ms for the first request on a new instance, with priming (see [Function size](#function-size)). No provisioned concurrency is used: it would cost while idle and the concurrency cap would not allow reserving any.
- **API throttling as abuse protection.** The same limit that caps a flood caps its cost and the pressure on DynamoDB.

### Function size

The API function runs at **128 MB** on arm64, chosen by measurement with [AWS Lambda Power Tuning](https://github.com/alexcasalboni/aws-lambda-power-tuning): 50 warm invocations of `POST /v1/sessions` at each size.

**Warm requests are I/O-bound.** The average was about **4.7 ms at every size from 128 to 1024 MB**: the time goes to the DynamoDB call, not to CPU. More memory buys no speed, so the smallest size is the cheapest, at about $0.12 of Lambda duration per million sessions (see [Cost](#cost)).

**The cold path told a different story.** The first request on a new instance (one sample per size, so indicative rather than statistical):

| Memory | Init | First request | Cold path |
|---|---|---|---|
| 128 MB | ~90 ms | 1,515 ms | ~1,600 ms |
| 256 MB | ~90 ms | 561 ms | ~650 ms |
| 512 MB | ~90 ms | 287 ms | ~380 ms |
| 1024 MB | ~90 ms | 158 ms | ~250 ms |
| **128 MB, primed** | **215 ms** | **42 ms** | **~257 ms** |

The slow first request is the DynamoDB connection being set up (TLS handshake, credentials, SDK warm-up), which is CPU-bound, and CPU scales with memory. Lambda's init phase is not throttled the same way, so the function now makes one cheap `GetItem` during init (`prime` in `backend/cmd/api/main.go`, bounded to 2 seconds, failure only logged). Priming took 104 ms of the 215 ms init, and the first request dropped to 42 ms.

**Result:** 128 MB with priming has the cold path of 1024 MB without it, at an eighth of the warm cost. The exporter stays at 256 MB: it runs asynchronously, so nobody waits on its cold start.

### Cost

Formula, per session: `14 x (API Gateway request) + 14 x (Lambda request) + 14 x (average duration x memory) x (price per GB-second) + (DynamoDB write units x price) + (DynamoDB read units x price)`. Not counted: CloudFront, S3, KMS requests, CloudWatch Logs, X-Ray, data transfer, and the free tiers.

Unit prices, as shown on the AWS pricing pages on 18 Dec 2026 (the pages showed **US East (N. Virginia)** list prices; eu-central-1 can differ, so check the page for the region before using them):

| Service | Unit price | Source |
|---|---|---|
| API Gateway HTTP API | $1.00 per million requests (first 300 million a month) | [pricing](https://aws.amazon.com/api-gateway/pricing/) |
| Lambda, arm64 | $0.20 per million requests; $0.0000133334 per GB-second (first tier) | [pricing](https://aws.amazon.com/lambda/pricing/) |
| DynamoDB on-demand, Standard | $0.625 per million write request units; $0.125 per million read request units; $0.25 per GB-month storage; PITR $0.20 per GB-month; no charge for stream reads by a Lambda trigger | [pricing](https://aws.amazon.com/dynamodb/pricing/on-demand/) |
| CloudFront, S3, KMS, CloudWatch | not used in the estimate | [CloudFront](https://aws.amazon.com/cloudfront/pricing/), [S3](https://aws.amazon.com/s3/pricing/), [KMS](https://aws.amazon.com/kms/pricing/), [CloudWatch](https://aws.amazon.com/cloudwatch/pricing/) |

**ESTIMATE: about $39 per million sessions** (API Gateway 14.00, Lambda requests 2.80, Lambda duration 0.12, DynamoDB writes 20.00, DynamoDB reads 1.63), on these assumptions: 5 ms billed (the measured 4.7 ms, rounded up to Lambda's 1 ms billing) at 128 MB per request; about 32 write units per session (the start is a transaction of two items, billed at twice the rate; later writes are standard writes of an item assumed to average 2 KB, with a larger item at completion); about 13 read units per session (one strongly consistent read of an item under 4 KB per write request). The write size is the least certain input, and DynamoDB writes and API Gateway are the two big items. It is a planning figure, not an invoice. The fixed cost of an idle stack is dominated by the KMS key (about $1 a month, `infra/README.md`).

## 10. Security and privacy

- **No identifiers.** The quiz collects no name, email or other identifying detail, and does not log client IPs.
- **The session ID is a credential.** There are no accounts, so the ID (128 random bits from `crypto/rand`, 22 URL-safe characters) is the only thing that grants access. It appears in logs only as the first 8 hex characters of its SHA-256; it never appears in an S3 object key (the exporter uses the full SHA-256 of it); and API Gateway access logs record the route pattern, not the path. A malformed ID gets the same 404 as an unknown one, so the API does not say which formats are valid.
- **Headers and CSP.** CloudFront adds HSTS (2 years, include subdomains), `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, a referrer policy, and a content security policy that allows only the site's own origin (`default-src 'self'` and a short list of `'self'` directives, `frame-ancestors 'none'`). API responses are `Cache-Control: no-store`. See [ADR: single origin](docs/adr/cloudfront-single-domain-csp.md).
- **No third-party resources.** No analytics, no external fonts or scripts. The typeface is bundled.
- **Cloudflare is DNS only.** The `quiz` record points at CloudFront and is not proxied, so nothing in front of the page can inject scripts and the no-tracking statement stays true.
- **Bodies are bounded and strict.** 8 KiB cap, JSON only, no unknown fields.
- **Keyless deploys.** GitHub receives a short-lived OIDC token and exchanges it for one role. Two things make the trust narrow, and a third makes it stronger than the usual setup ([ADR: keyless deploys](docs/adr/keyless-oidc-role-split.md)):
  1. *Execution-role split.* The deploy role can only ask CloudFormation to deploy one named stack and pass one role to it; the role CloudFormation uses (`CfnExecutionRole`) holds the permissions to create resources, only for names starting with `recovery-quiz-`. GitHub never creates resources itself.
  2. *Environment, not branch.* The trust requires the subject `...:environment:production`, and that environment only accepts deployments from `main`. A pull request, a fork or any other job gets a different subject and is refused.
  3. *Immutable IDs in the subject.* The subject names the repository and its owner by numeric ID as well as by name (`owner@id/repo@id`). If the repository were deleted and re-created under the same name, it would get new IDs and could never inherit the trust, which a name-only match cannot guarantee.

## 11. CI/CD

`.github/workflows/ci-cd.yml` runs on every pull request and every push to `main`; the deploy job runs only on a push to `main`.

```mermaid
flowchart LR
    T[pull request<br/>or push to main] --> backend & integration & fhir & template & web
    backend[backend] --> G{all green?}
    integration[integration] --> G
    fhir[fhir] --> G
    template[template] --> G
    web[web] --> G
    G -->|push to main only| D1[deploy: OIDC to the deploy role]
    D1 --> D2[sam build]
    D2 --> D3[sam deploy<br/>CloudFormation, execution role]
    D3 --> D4[upload the tested site<br/>sync to S3]
    D4 --> D5[invalidate CloudFront]
    D5 --> D6[smoke test: a whole quiz<br/>through the public host]
```

| Job | What it proves |
|---|---|
| `backend` | Every Go file is `gofmt`-formatted; `go vet` passes; all Go tests pass with the race detector; the real questionnaire and scoring files pass the validator (including the 12-question proof). |
| `integration` | The DynamoDB adapter's conditional writes and transaction work against the real DynamoDB engine (DynamoDB Local), including a concurrent idempotent start. |
| `fhir` | The official HL7 FHIR validator accepts the golden Questionnaire and QuestionnaireResponse files against FHIR R4. These files are produced by the same mapping code the API and the exporter use. |
| `template` | `sam validate --lint` (cfn-lint) passes on the stack template and the bootstrap template. |
| `web` | The generated API types match `api/openapi.yaml`; type check and lint pass; web unit tests pass; the site builds; the Playwright end-to-end tests and the axe accessibility checks pass, on a phone-size and a desktop-size viewport. The build that was tested is the build that is shipped. |
| `deploy` | Needs all five above. Builds, deploys the stack, uploads the site (assets with a one-year immutable cache, `index.html` last and always revalidated), clears the CDN cache, and finally walks a whole quiz through the public host. The pipeline is green only if the live site works. |

**Branch protection.** `main` is a protected branch: changes arrive through pull requests with the checks above green. That is a repository setting, not a file, so it is not visible in the code. **Dependabot** (`.github/dependabot.yml`) opens weekly pull requests for outdated Go modules and GitHub Actions.

### The first deploy: four lessons

Only a real deploy could reveal these. Each was diagnosed from evidence, not guessed ([`docs/JOURNEY.md`](docs/JOURNEY.md), phase 10):

1. **The CloudFormation role must be allowed to expand the SAM transform itself.** Without `CreateChangeSet` on the AWS-owned transform, the stack could not even be planned; and a table encrypted with our key needed KMS grants, allowed only through DynamoDB.
2. **`samconfig.toml` pointed the deploy at the source template.** The package then contained Go source instead of the compiled binary and the function failed with `Runtime.InvalidEntrypoint`. The deploy now uses the built template.
3. **A job that declares an environment gets an OIDC subject naming the environment, not the branch.** The trust was changed to the environment, which accepts only `main`.
4. **GitHub's real subject carries immutable numeric IDs** (seen in CloudTrail). The trust now uses them. A related trap: `cloudformation deploy` keeps the previous parameter values on an existing stack, so a changed default does not apply until it is passed explicitly (`infra/README.md`).

## 12. Question design and evidence

**How the questions were derived.** Each domain is built on constructs from validated instruments and sport-science consensus (the Insomnia Severity Index, the Perceived Stress Scale, the Hooper Index, the Short Recovery and Stress Scale, session-RPE and others) but **every question and every suggestion is written in our own words**. That is deliberate: most of these instruments are copyrighted. The ISI is proprietary (Mapi Research Trust), the PSS requires permission, the recovery-stress scales are published in a copyrighted manual, and only WHO-5 is openly licensed (CC BY-NC-SA 3.0 IGO); no item from any of them is reproduced.

**What is scored, and why.** Every question is scored 0-4, because a fixed-length design needs every domain to carry exactly three scored questions. The evidence supports the *direction* of most items, not thresholds. Only two thresholds rest on a consensus statement: 7 or more hours of sleep (AASM and SRS, `E S12`) and the importance of regular sleep times (NSF, `B S12`, which gives no numeric threshold; our band edges are our own). Caffeine, alcohol and screens rest on meta-analyses of associations, which support softer claims, so their tips say what the research shows without hour figures and dose advice. The points assigned to each answer, and the band edges, are design choices and are presented as such. ACWR was dropped on purpose: it needs daily data and is heavily criticised (`E S16`); the training opener asks "compared with your usual, how hard was your training this week?" instead.

**Guardrails.** No diagnosis, no clinical or mental-health cut-offs, no medication, supplement or dose advice. Low mood gets a habit-level tip with a gentle pointer to talk to someone, never clinical language.

**Evidence reference key.** Every suggestion carries `evidence` references. They are keys into the research notes behind the project: `E S#` is a source in the recovery-evidence note, `B S#` in the sleep-habits note, `A x.y` a section of the training-load note. The full table, with a citation, a link and a strength label for each of the 20 references used in `backend/content/scoring.v1.json`, is in [`docs/evidence.md`](docs/evidence.md). In summary:

| Strength | References |
|---|---|
| Consensus statements | `E S12` (AASM/SRS sleep duration), `E S13` (sleep and the athlete), `E S18` (deloading Delphi), `E S20` (recovery and performance in sport), `B S12` (NSF sleep regularity) |
| Meta-analyses | `B S1` (caffeine, 24 studies), `B S2` (alcohol, 27 studies), `B S5` and `B S6` (screens, observational) |
| Systematic review | `E S21` (subjective measures respond to training load) |
| Position statements | `E S22-S24` (ACSM, NATA, ISSN: hydration and nutrition) |
| Narrative review, critique, method or practice | `E S10` (load spikes), `E S16` (critique of ACWR), `E S5` (Hooper Index), `E S7` (TQR), `E S19` (coaches' practice) |
| Validated instruments, constructs only | `E S2` (ISI), `E S3` (PSS), `A 1.4` (SRSS and ARSS) |
| Single study, with a conflicting review | `A 1.5` (rest days) |

## 13. Limits and unfinished parts

- **The score is not validated.** It has not been tested against injury, illness or performance, and neither have the composite scores in the literature. It is a structured way to reflect on habits, not a measurement.
- **Weights and band edges are design choices.** Equal weights and the 80/60/40 band edges are not derived from evidence. The sleep regularity bands are our own cut-offs.
- **Answer points are design choices.** The evidence supports the direction of an item, not a numeric value.
- **Anonymous means no longitudinal comparison.** Sessions are not linked to a person, so there is no "same person next week", and no result can be compared with an earlier one as the same individual ([ADR: anonymous by design](docs/adr/anonymous-by-design.md)). Comparisons across people hold, because everyone answers three scored questions per domain.
- **"Deleted after 30 days" is true in the sense that matters, with a nuance.** A session cannot be read after 30 days (code enforces it). Physical removal by DynamoDB TTL follows, typically within days. Point-in-time recovery is on with a 35-day window, so a restorable copy can exist for up to 35 days. A deployment with a strict deletion promise would shorten or disable PITR for this table ([ADR: 30-day retention](docs/adr/retention-ttl-and-service-side-expiry.md)).
- **The exporter is a file drop, not an EMR integration.** It writes a valid FHIR QuestionnaireResponse to an encrypted bucket. Nothing reads that bucket, and the pipeline's role deliberately cannot, so the smoke test does not check exports. A real hand-off needs an adapter ([section 14](#14-evolution-path)). The FHIR files are checked by the HL7 validator in CI; the live bucket is not.
- **The performance targets are partly measured.** The function's warm time (about 4.7 ms) and cold path (about 257 ms) are measured; the memory size was chosen from them ([section 9](#function-size)). End-to-end p95 under 300 ms per answer, as a user sees it, has not been load-tested, and the cold-path figures are one sample each.
- **Throughput is capped by account settings** (Lambda concurrency 10, the API route throttle). The documented mitigation needs no Go code.
- **The mobile app has no automated tests yet.** The React Native (Expo) client in `mobile/` uses the same API contract and client package as the web app, and was checked by type checking and bundling only, locally: CI does not build it.
- **Automated accessibility checks are not a full audit.** Manual testing with assistive technology has not been done beyond keyboard-only operation, which has an end-to-end test.
- **Single region** (eu-central-1). No WAF in front of CloudFront.
- **Nothing is stubbed in the running system.** Everything described above is deployed code, except where this section says otherwise.

## 14. Evolution path

(The ADRs link to this section as `#15-evolution-path`; the section numbers shifted once during writing, and this is that section.)

1. **Accounts that claim an anonymous session.** Add Amazon Cognito and the HTTP API's JWT authorizer. A signed-in user claims an existing session ID, which then belongs to an identity; the session ID stops being the only credential. This also opens longitudinal use.
2. **A `RecordSink` adapter to a real EMR.** Today the exporter writes a FHIR QuestionnaireResponse to S3. The same event would feed an adapter behind an interface: a FHIR API (QuestionnaireResponse create), HL7 v2 messaging, or a vendor API, whichever the EMR offers. The mapping layer already exists; only the sink changes, and a QuestionnaireResponse needs a `subject` once there is an identity to put in it.
3. **Lab and genetics ingestion.** The same pattern in the other direction: another adapter that turns lab results (typically HL7 v2 or FHIR Observations) into inputs the engine can use, behind the same ports.
4. **The weekly loop and comparability.** Once accounts exist, comparing a person's result week to week needs a comparable measure. The options considered, in order of effort: anchor items (a few fixed questions asked every time), common-item comparison (compare only on the questions both weeks share), path stability (keep a person's deep-dive stable between weeks), and item response theory calibration (put different questions on one scale).
5. **Multi-region.** DynamoDB global tables and a second region behind the same CloudFront distribution, if availability requirements demand it. Documented, not built.
6. **A WAF in front of CloudFront.** One attachment point, which is what the single-domain design is for.

## 15. How this was built

I set the direction, made the decisions and reviewed the work. The research and the implementation ran through the development pipeline in my home lab: AI agents working to my specifications, with reviews and tests at each step, and my own checks on the Docker stack, the integration tests and the live site. The decisions are recorded in [`docs/adr/`](docs/adr/README.md), and the order in which things happened, including the dead ends and the four problems of the first deploy, is in [`docs/JOURNEY.md`](docs/JOURNEY.md).
