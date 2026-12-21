# Architecture

The technical detail behind the [README](../README.md): the deployed system, the code layout, the quiz engine, the API, storage, security and the pipeline. The reasoning for each choice is in the README and the [decision records](adr/README.md).

## The deployed system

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

The browser talks to one origin, and the mobile app calls the same address for `/v1/*`. CloudFront serves the static site from a private bucket and forwards `/v1/*` and `/healthz` to the HTTP API, so there is no CORS ([ADR: single origin](adr/cloudfront-single-domain-csp.md)). Logs go to CloudWatch with 14-day retention. Both functions have X-Ray tracing on.

## Answering one question

This is the `PUT /v1/sessions/{id}/answers/{linkId}` path, including the conditional write and the 409 and idempotent paths.

```mermaid
sequenceDiagram
    participant B as Client (web or phone)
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

## Code layout: ports and adapters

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
docs/                        architecture, development, scalability, journey, ADRs, evidence key
```

The dependency rule: dependencies point inwards. `questionnaire` imports nothing from the project; `scoring` imports `questionnaire`; `session` imports both and defines the interfaces it needs; the adapters (`httpapi`, `fhir`, `store/*`) import the domain and application packages, never the other way round. The service knows `Repository`, not DynamoDB: the DynamoDB SDK appears only in `internal/store/dynamo`, plus the Lambda and S3 clients in `cmd/`. The same service runs on the memory store in unit tests and on DynamoDB in production.

## The quiz engine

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
- **Equal weights, and why.** The overall score is the mean of the four domain scores with equal weights. No published study defines how to weight sleep, training, wellbeing and stress into one score, and the composite scores of commercial wearables do not publish theirs; research instruments such as the Hooper Index use equal weights. The weights are data (`weights` in `scoring.v1.json`), so changing them is a new scoring version. This is a design choice, not an evidence-derived formula ([ADR: equal domain weights](adr/equal-domain-weights.md)).
- **Exact arithmetic, one rounding.** Points are integers; domain scores are exact fractions (`math/big.Rat`); the overall score is computed from the exact domain values, not from rounded ones. Each displayed number is rounded once, half up. The same answers give the same result on any machine ([ADR: exact arithmetic](adr/exact-arithmetic.md)).
- **Bands** (on the rounded overall score): 80 and above "Well recovered", 60 to 79 "Mostly recovered", 40 to 59 "Under-recovered", below 40 "Recovery needs attention". The edges are design choices.
- **Versions stored.** Every session records the questionnaire URL and version and the scoring version it started on, and a finished result stores them again with the per-question breakdown, so it can be re-scored and audited.

### Suggestions

- **One grammar.** Suggestion rules use the same condition grammar and the same evaluator as the questionnaire's branching, so there is one set of semantics and one set of tests. There are 33 rules (one per question) and 4 "maintain" rules (one per domain).
- **Selection** (`backend/internal/scoring/suggest.go`): triggered rules are ordered by the weakness of their domain (weakest first, ties in domain order), then by priority, then by rule ID, so the order never depends on file order. The top three are kept, **at most two from one domain**. If fewer than two rules fired, maintain rules fill the gap, one per domain, weakest first.
- **Traceable.** Each suggestion carries `triggeredBy`: the questions and answers that fired it. It also carries `evidence`: reference keys explained in [`evidence.md`](evidence.md). The result screen shows "Because you answered: ...".

## API

The contract is [`api/openapi.yaml`](../api/openapi.yaml) (OpenAPI 3.1). The typed API client in `packages/api-client` is generated from it and used by both the web and the mobile app; CI fails if the generated types drift. A contract test, `backend/internal/httpapi/harness_test.go`, validates every response the server produces in any HTTP test against the spec (`kin-openapi`).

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

- `POST /v1/sessions` with an `Idempotency-Key` (8 to 64 characters: letters, digits, `-`, `_`) creates the session and the key record in one DynamoDB `TransactWriteItems` call. A repeat returns the first session with `Idempotent-Replayed: true` ([ADR: idempotent start](adr/idempotent-start-transact-write.md)). The key is remembered for 24 hours.
- `PUT` of an answer identical to the stored one is a no-op: nothing is written and the version does not change.
- Every write carries `expectedVersion`; a different answer with a stale version gets `409`. The write is a conditional `PutItem` (`version = expected`), so two racing writes cannot both win.
- `POST .../complete` on a completed session returns the stored result.

An unknown route returns the same problem-document shape (`TestUnknownAddressAndMethods`).

## Storage

**Why DynamoDB.** The data is one small, self-contained record per session (at most 12 answers, a frozen result, timestamps), read and written whole by one client at a time. The needs are: no accepted answer ever lost, safe concurrent writes, automatic expiry, no standing cost, no connection management from short-lived functions. DynamoDB gives all of them directly: conditional writes for concurrency and idempotency, transactions for the start, TTL for expiry, on-demand billing so idle is free, and an HTTP API so a function needs no connection pool or VPC.

**Why not PostgreSQL on RDS for this shape.** A relational database would add a VPC, connection pooling for functions that start and stop (a proxy or similar), and a cost while nobody uses the service, in exchange for joins and ad-hoc queries that an anonymous quiz does not need. That trade changes when the product needs relational queries across patients, which is the point at which an EMR-side store is the right place for them anyway ([ADR: one item, optimistic locking](adr/dynamodb-single-item-optimistic-locking.md)).

**The model.** One table, partition key `pk`. Two kinds of item: `SESSION#<id>` (the session) and `IDEMP#<key>` (an idempotency key pointing at its session, 24-hour life). A session write is a conditional `PutItem` of the whole item with the condition `version = expected`. Reads are strongly consistent.

**Expiry.** A session lives 30 days after its last write; every write extends it. The item carries a `ttl` attribute, so DynamoDB deletes it eventually. DynamoDB TTL is lazy and an expired item can stay readable for days, so the service checks expiry itself and answers `410 session_expired` ([ADR: 30-day retention](adr/retention-ttl-and-service-side-expiry.md)).

**Recovery.** Point-in-time recovery is on (restore to any second of the last 35 days) and the table has deletion protection and a `Retain` policy. See the [limits in the README](../README.md#limits) for how PITR interacts with the 30-day promise.

**Encryption.** The table is encrypted with the customer-managed key ([ADR: customer-managed key](adr/customer-managed-kms-key.md)): its policy lets the account use it only through DynamoDB (or S3 for the export bucket), it rotates yearly, and it is retained if the stack is deleted.

## Security

- **No identifiers.** The quiz collects no name, email or other identifying detail, and does not log client IPs.
- **The session ID is a credential.** There are no accounts, so the ID (128 random bits from `crypto/rand`, 22 URL-safe characters) is the only thing that grants access. It appears in logs only as the first 8 hex characters of its SHA-256; it never appears in an S3 object key (the exporter uses the full SHA-256 of it); and API Gateway access logs record the route pattern, not the path. A malformed ID gets the same 404 as an unknown one, so the API does not say which formats are valid.
- **Headers and CSP.** CloudFront adds HSTS (2 years, include subdomains), `X-Content-Type-Options: nosniff`, `X-Frame-Options: DENY`, a referrer policy, and a content security policy that allows only the site's own origin (`default-src 'self'` and a short list of `'self'` directives, `frame-ancestors 'none'`). API responses are `Cache-Control: no-store`. See [ADR: single origin](adr/cloudfront-single-domain-csp.md).
- **No third-party resources.** No analytics, no external fonts or scripts. The typeface is bundled.
- **Cloudflare is DNS only.** The `quiz` record points at CloudFront and is not proxied, so nothing in front of the page can inject scripts and the no-tracking statement stays true.
- **Bodies are bounded and strict.** 8 KiB cap, JSON only, no unknown fields.
- **Keyless deploys.** GitHub receives a short-lived OIDC token and exchanges it for one role. Two things make the trust narrow, and a third makes it stronger than the usual setup ([ADR: keyless deploys](adr/keyless-oidc-role-split.md)):
  1. *Execution-role split.* The deploy role can only ask CloudFormation to deploy one named stack and pass one role to it; the role CloudFormation uses (`CfnExecutionRole`) holds the permissions to create resources, only for names starting with `recovery-quiz-`. GitHub never creates resources itself.
  2. *Environment, not branch.* The trust requires the subject `...:environment:production`, and that environment only accepts deployments from `main`. A pull request, a fork or any other job gets a different subject and is refused.
  3. *Immutable IDs in the subject.* The subject names the repository and its owner by numeric ID as well as by name (`owner@id/repo@id`). If the repository were deleted and re-created under the same name, it would get new IDs and could never inherit the trust, which a name-only match cannot guarantee.

## CI/CD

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

Only a real deploy could reveal these. Each was diagnosed from evidence, not guessed ([`JOURNEY.md`](JOURNEY.md), phase 10):

1. **The CloudFormation role must be allowed to expand the SAM transform itself.** Without `CreateChangeSet` on the AWS-owned transform, the stack could not even be planned; and a table encrypted with our key needed KMS grants, allowed only through DynamoDB.
2. **`samconfig.toml` pointed the deploy at the source template.** The package then contained Go source instead of the compiled binary and the function failed with `Runtime.InvalidEntrypoint`. The deploy now uses the built template.
3. **A job that declares an environment gets an OIDC subject naming the environment, not the branch.** The trust was changed to the environment, which accepts only `main`.
4. **GitHub's real subject carries immutable numeric IDs** (seen in CloudTrail). The trust now uses them. A related trap: `cloudformation deploy` keeps the previous parameter values on an existing stack, so a changed default does not apply until it is passed explicitly (`infra/README.md`).
