# The journey: how Recovery Quiz was planned, researched and built

A chronological record of what was decided, in what order, and why. Each decision that shaped the system also has its own record in [`docs/adr/`](adr/README.md); links are given where a decision is made. The evidence behind the suggestions is in [`docs/evidence.md`](evidence.md). The main description of the finished system is the [README](../README.md).

Dates are December 2026.

---

## Phase 0: Understanding the assignment

**Input:** "Recovery kviz": a web quiz on training and recovery with 8 to 12 questions, at least one conditional question, a 0-100 score with per-domain scores and 2 to 3 traceable suggestions, Go on AWS Lambda, serverless, infrastructure as code, resilience (refresh, double submit, invalid input), tests, and a README with a HIPAA section. Due Tuesday 22 Dec.

## Phase 1: Defining the stages

Stages, in order:

1. Deep research (in parallel with design)
2. Scoring engine and question architecture
3. System design and scalability predictions (the main justification for the technology choices)
4. Backend architecture (including testing, resilience, validation and security)
5. AWS integration, CI/CD and deployment
6. Web app design (accessibility, security, resilience, validation and visual design)
7. Mobile app
8. Technology summary, each choice justified from the system design

## Phase 2: Research

Four research passes, every claim sourced and labelled by evidence strength (consensus statement, meta-analysis, systematic review, single study, practice):

1. **Sleep and recovery evidence:** validated instruments (PSQI, ISI, PSS-10, WHO-5, Hooper Index, RESTQ-Sport, TQR, session-RPE, ACWR) with their licence status; thresholds; domain weighting; safe wording; branching ideas.
2. **FHIR and HIPAA on AWS:** FHIR R4 Questionnaire and QuestionnaireResponse (`linkId`, `answerOption`, `enableWhen`, `ordinalValue`), Go FHIR libraries, HIPAA-eligible AWS services, the BAA, the Security Rule safeguards mapped to AWS features, common PHI leaks in serverless systems, how intake data reaches EMRs.
3. **Deep dive, training load and weighting:** after the first pass leaned on weak evidence, a second targeted search on measuring training load without daily data and on how composite wellness scores are weighted.
4. **Deep dive, sleep habits and the question bank:** meta-analyses on caffeine (24 studies), alcohol (27 studies), screens, and sleep regularity (2023 National Sleep Foundation consensus); a draft bank of questions.

**Key findings that drove decisions:**

- No published evidence supports any particular weighting of sleep, training, wellbeing and stress in one score; research instruments use equal weights.
- Most validated questionnaires are copyrighted; only WHO-5 is openly licensed.
- ACWR (acute:chronic workload ratio) is heavily criticised and needs daily data.
- Only sleep duration (7+ hours, AASM/SRS consensus) and sleep regularity (NSF consensus) are strong enough to anchor a score band; caffeine, alcohol and screens were first thought to support soft suggestions only (see Phase 8 for the final design).
- The Go FHIR libraries are stale or pre-1.0.

## Phase 3: Scoring engine and question architecture

**Principle:** three pure parts with no I/O: the definition, the flow engine and the scoring engine. Same input, same output, by construction.

Decisions:

- Questionnaire definitions are versioned, FHIR-shaped JSON embedded in the binary; published versions are immutable ([ADR: versioned questionnaire](adr/questionnaire-as-versioned-data.md)).
- A dedicated validator checks structure, references (conditions may only reference earlier questions, so no cycles are possible) and scoring consistency, and proves the path length. It runs at startup, in tests and in CI.
- Users can go back and edit answers; answers to questions that become disabled are dropped (as FHIR requires).
- Format: a questionnaire, not a game; the assessment is about how the system is built.
- Own question wording on the constructs of validated instruments, cited as inspiration ([evidence](evidence.md)).
- Equal domain weights, held in the scoring configuration and stated in the README as a design choice; sleep gets prominence through the suggestions instead ([ADR: equal domain weights](adr/equal-domain-weights.md)).
- Sleep scored in bands (7+ h, 6 to 7 h, under 6 h) and regularity in three bands; naps dropped; ACWR dropped in favour of "this week compared with usual".
- No diagnosis, no mental-health cut-offs, no medication, supplements or dosages anywhere.
- Suggestions are declarative rules using the same condition grammar as branching (one evaluator, one set of tests), each carrying the answers that triggered it.
- Integer arithmetic with one documented rounding step; every result stores the questionnaire and scoring versions plus the raw answers, so it can be re-scored and audited ([ADR: exact arithmetic](adr/exact-arithmetic.md)).
- A README "Limits" section: the score is not validated against injury or performance, and neither are composite scores in the literature.

## Phase 4: System design and scalability predictions

- Non-functional targets: p95 under 300 ms per answer, no accepted answer ever lost, no identifiers collected, about EUR 0 at demo scale.
- Load model: one quiz is about 14 requests. A campaign spike of 10,000 sessions in 10 minutes is about 230 requests per second and needs about a dozen concurrent Lambdas. The first limits are account quotas, not the architecture.
- Fully serverless: nothing runs, and nothing bills, while nobody uses it.

Decisions:

- One API Lambda with an internal router: a shared pool of warm instances, fewer cold starts, simpler infrastructure ([ADR: one Lambda, internal router](adr/one-lambda-internal-router.md)).
- API Gateway HTTP API in front, for throttling and a path to a JWT authorizer with Cognito later ([ADR: HTTP API over a Function URL](adr/http-api-over-function-url.md)).
- DynamoDB on demand; one item per session with optimistic locking ([ADR: one item, optimistic locking](adr/dynamodb-single-item-optimistic-locking.md)).
- The hand-off to the record is built, not only described: on completion, DynamoDB Streams triggers an exporter Lambda that writes a FHIR QuestionnaireResponse to an encrypted S3 bucket, with retries and a dead-letter queue ([ADR: FHIR at the boundaries](adr/fhir-at-the-boundaries-and-exporter.md)).
- Observability: structured JSON logs (never answer content), X-Ray tracing, CloudWatch alarms.
- Single region (eu-central-1); multi-region documented, not built.

## Phase 5: Backend architecture

- Ports and adapters: the domain packages import nothing from the project's infrastructure; the session service knows interfaces, not DynamoDB; AWS sits at the edges. Go standard-library router; the same handler runs locally as an HTTP server and on Lambda.
- API: start a session, resume it, answer or edit a question (one PUT per question, idempotent by HTTP semantics), complete it (freezes the result), fetch the result, fetch the definition as a FHIR Questionnaire.
- Resilience: refresh resumes from the server; identical answers are no-ops; stale clients get 409 with the current state; an Idempotency-Key on start prevents duplicate sessions ([ADR: idempotent start](adr/idempotent-start-transact-write.md)); double completion returns the same result; strict validation; expired sessions return 410. Errors follow RFC 9457 with stable codes.
- Data: one table; a session item with versions, answers, status, frozen result and a TTL; idempotency items with a 24-hour TTL. Session IDs are 128-bit random tokens, logged only as a hash.
- Retention: sessions are deleted automatically 30 days after the last activity ([ADR: 30-day retention](adr/retention-ttl-and-service-side-expiry.md)).
- Security: least-privilege IAM per Lambda, API throttling, a customer-managed KMS key for the table and the bucket ([ADR: customer-managed key](adr/customer-managed-kms-key.md)), TLS everywhere, no secrets at all.
- Testing: domain (table-driven, golden personas, property tests, fuzzing), service (in-memory repository), HTTP (every status and error body), DynamoDB adapter against DynamoDB Local in CI, FHIR output checked with the official HL7 validator, and a live smoke test after each deploy.
- Docker for local development and CI; the Lambda ships as a zip on provided.al2023, not a container image: smaller package, faster cold starts, no registry ([ADR: Docker for dev, zip for Lambda](adr/docker-for-dev-zip-for-lambda.md)).

## Environment setup

- Toolchain on the development machine: Go 1.26, AWS CLI 2.40, SAM CLI 1.175, GitHub CLI.
- AWS account on the Free plan with credits, in eu-central-1. The root account is protected with MFA and not used day to day; an IAM administrator user has its own MFA, and the CLI signs in with short-lived credentials (`aws login`), so no long-lived keys exist on disk.

## Phase 6: AWS integration and CI/CD

Decisions:

- Infrastructure as code with AWS SAM (CloudFormation underneath, HIPAA-eligible, native Go builds). CDK and Terraform were considered; neither adds anything this system needs.
- The template declares: a customer-managed KMS key; the sessions table (on demand, TTL, point-in-time recovery, encrypted, streams on); the API function (Go, arm64, least-privilege role, X-Ray); the HTTP API (throttling, access logs without bodies); the exporter function (stream trigger with event filtering on completion, retries, batch bisection, dead-letter queue); the export bucket (encrypted, private, TLS-only, versioned, 30-day expiry matching the retention promise); CloudFront in front of the web bucket; log groups with explicit 14-day retention; alarms (5xx, errors, throttles, DLQ not empty) emailed through SNS.
- Single domain: CloudFront serves the web app and forwards `/v1/*` to the API, so the browser talks to one origin (no CORS), TLS terminates at the edge, and a WAF could be added in one place ([ADR: single origin](adr/cloudfront-single-domain-csp.md)).
- Custom domain `quiz.mickovski.com` (DNS at Cloudflare): an ACM certificate validated by DNS; the record is DNS-only, not proxied, so no Cloudflare feature can inject anything into the pages and the no-tracking promise stays true.
- CI on every push and pull request: formatting, vet, unit tests with the race detector, the content validator, DynamoDB Local integration tests, the HL7 FHIR validator, web lint/test/build, template lint. Deploy on merge to `main`: keyless OIDC authentication, SAM deploy, web upload with cache invalidation, a live smoke test.
- Keyless deploys: GitHub authenticates to AWS with short-lived OIDC tokens; only this repository's `production` environment, which accepts deployments only from `main`, may assume the deploy role. No AWS keys exist in GitHub. The trust and the roles live in a small bootstrap stack deployed once by hand ([ADR: keyless deploys](adr/keyless-oidc-role-split.md)).
- Dependabot for Go modules and GitHub Actions.
- Lambda at 256 MB on arm64 as the starting point, to be measured with AWS Lambda Power Tuning after the first deploy; the measured result decides the final size.

## Phase 7: Repository and first build card

- One monorepo under the personal account rather than a GitHub organization: the clients share one API contract with the backend, and one pipeline deploys everything ([ADR: one monorepo](adr/monorepo.md)).
- The first build task (the domain engine) went to the development pipeline with a lean workflow: tests first per package, one final gate, no redundant review runs.
- Two refinements made while briefing: path bounds are proven structurally (path length = base + min(cap, eligible follow-ups)) instead of enumerating a million paths; answered follow-ups are "pinned" so an answer never silently disappears unless an earlier edit disables it.

## Phase 8: Rethinking the question flow

- Question bank v1 (10 fixed base questions plus up to 2 follow-ups) was reviewed and rejected: 10 of every 12 questions were identical for everyone, so the branching barely showed and the quiz felt the same for everyone.
- New design (v2): a fixed length of exactly 12 for everyone. Four openers (one per domain) give a quick check across all areas, then each domain gets a two-question deep-dive chosen by the answers, weakest domain first, finishing one area before the next. Every question is scored ([ADR: exactly 12 questions](adr/exactly-12-adaptive-questions.md)).
- Fairness: every domain always has exactly three scored questions, and scores are normalised, so nobody scores higher or lower by being asked more or fewer questions. This also meant caffeine, alcohol and screen questions became scored items; the disclaimer covers them.
- Variety: 6 possible question sequences per domain, 1,296 distinct question sets in total, millions of answer paths. Branches may share a question (a DAG rather than a strict tree).
- Exactly 12 becomes a structural guarantee: the validator proves every domain has a guaranteed depth of 2 (no dead ends) and caps it at 2.
- Week-to-week comparability was considered (anchor items, common-item comparison, path stability, IRT calibration) and deliberately not built: sessions are anonymous, so there is no "same person next week" ([ADR: anonymous by design](adr/anonymous-by-design.md)).

## Phase 9: Building it

- The build ran as small, sequential cards through the development pipeline in my home lab, each reviewed before the next: engine v2 with the real content, session service plus HTTP API plus OpenAPI contract, DynamoDB plus Lambda mode plus Docker plus FHIR mapping, infrastructure plus CI/CD, web foundation, result screen plus end-to-end tests.
- Verified locally: the Docker Compose stack, idempotent replay against DynamoDB Local, and the integration tests.
- Lambda concurrency cap of 10 on the new account: deliberately not raised ([ADR: concurrency cap](adr/not-raising-the-lambda-concurrency-cap.md)). [Scalability and cost](SCALABILITY.md) documents the prediction (the spike scenario needs about 12) and the mitigation (a quota increase, no code change).

## Phase 10: First deploy

Four things only a real deploy could reveal, each diagnosed from evidence rather than guessed:

1. **The CloudFormation service role must be allowed to expand the SAM transform itself** (`CreateChangeSet` on the AWS-owned transform ARN), plus KMS grants for a table encrypted with our key (only through DynamoDB).
2. **`samconfig.toml` pointed the deploy at the source template**, so the package contained Go source instead of the compiled binary (`Runtime.InvalidEntrypoint`). Deploy now uses the built template.
3. **A job with `environment: production` gets an OIDC subject naming the environment, not the branch.** The role now trusts the environment, and the environment only accepts deployments from `main`.
4. **CloudTrail showed that GitHub's real subject carries immutable numeric IDs** (`owner@id/repo@id`). Trusting the IDs is stronger: a repository re-created under the same name can never inherit the trust. A related trap: `cloudformation deploy` keeps previous parameter values on an existing stack, so a changed default does not apply unless the parameter is passed explicitly.

Result: every push to `main` runs formatting, vet, race-detector tests, DynamoDB Local integration tests, the official HL7 FHIR validator, template lint, web type checks, unit tests, Playwright end-to-end tests with axe accessibility checks, then deploys through keyless OIDC and smoke-tests a full quiz on the live site. Live at <https://quiz.mickovski.com> with the planned security headers.

## Phase 11: Finishing

The FHIR exporter (Streams to Lambda to encrypted S3, with a dead-letter queue and an alarm), this documentation, and the rundown page at <https://quiz.mickovski.com/rundown>. The page is part of the web app: a lazy-loaded route, hand-built SVG diagrams with no diagram library, and a text version of every diagram. Every fact on it comes from these documents and the code.

Six things came up on the way:

1. **The exporter looked broken, and was not.** The first smoke run after deploying it left no object in the export bucket. The stream trigger starts reading at the latest record, and it was still being enabled when that session completed, so the event was never delivered. A fresh run once the trigger was listening went through end to end: the filter matched the completed session, the exporter wrote a KMS-encrypted QuestionnaireResponse named by the SHA-256 of the session ID, and nobody waited on it.
2. **The deploy needed one more permission.** The exporter changes the KMS key's description (it now covers S3 as well as DynamoDB). The execution role could create keys and set their policies but not update a description, so the stack rolled back. The role gained `kms:UpdateKeyDescription` and `kms:ListAliases`, nothing broader, through the bootstrap stack before the change merged.
3. **The function size was measured, not guessed.** AWS Lambda Power Tuning (50 warm invocations of `POST /v1/sessions` at each size; the tool cannot read JSON logs, so the log format was switched to text for the run) showed warm requests are I/O-bound: about 4.7 ms at every size from 128 to 1024 MB. The first request on a new instance was a different story: 1,515 ms at 128 MB against 158 ms at 1024 MB, because setting up the DynamoDB connection needs CPU and CPU scales with memory. Priming the connection with one cheap read during init cut the first request at 128 MB to 42 ms, about 257 ms for the whole cold path, the same as 1024 MB unprimed, at an eighth of the warm cost. The function runs at 128 MB with priming ([Scalability, Function size](SCALABILITY.md#function-size)).
4. **The web code was reorganised by feature.** `web/src` had grown flat, with screens, primitives and the whole rundown side by side. It now has `app/`, `features/quiz/`, `features/rundown/` and `shared/`, and the 1,119-line rundown stylesheet is split per section (a rule moves to a section only when that section is the sole user of every class in it). Full-page screenshots of both pages at three widths and in both themes were pixel-identical before and after.
5. **CI broke without a code change.** `ubuntu-latest` moved to Ubuntu 26.04, whose image carries a Microsoft package source that answered 403. `apt-get update` failed, so Playwright could not install Chromium's system libraries and the web job stopped before any test ran. Every job, deploy included, is now pinned to `ubuntu-24.04`, the release Playwright supports, so an image change can no longer break the build.
6. **A mobile client on the same contract.** A React Native app built with Expo (`mobile/`) ports the web app's phone layout and its quiz logic, with the same resilience rules: resume after the app is closed, an Idempotency-Key on start, expected versions on every write, silent adoption of a newer state on a conflict. It uses the shared typed client from `packages/api-client` rather than a copy, so the web and the phone cannot disagree about the API. It stays out of the npm workspace, because React Native pins its own React version, so it is checked by type checking and bundling, not in CI. The FHIR record opens the phone's share sheet instead of a download.

Result: the full pipeline is green on `main`, and the live site serves the exporter, the documentation and the rundown page at 128 MB; the mobile app runs in Expo Go against the live API.
