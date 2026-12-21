// The deployed system, as data. Every fact here comes from README.md, docs/, the ADRs
// and infra/template.yaml; the diagram, the stacked list and the text version
// are all drawn from this one list, so they cannot disagree.

export const REPO = 'https://github.com/slavcho-m/recovery-quiz';
export const adr = (file: string) => `${REPO}/blob/main/docs/adr/${file}`;
export const readme = (anchor = '') => `${REPO}/blob/main/README.md${anchor}`;
export const doc = (file: string, anchor = '') => `${REPO}/blob/main/docs/${file}${anchor}`;

export type Kind = 'request' | 'data' | 'ops' | 'deploy';

export interface Link {
  label: string;
  href: string;
}

export interface DNode {
  id: string;
  label: string;
  /** Longer name for the detail panel, when the label is abbreviated to fit the box. */
  title?: string;
  group: string;
  kind: Kind;
  /** Grid position on the canvas (column 0-4, row 0-5). */
  col: number;
  row: number;
  /** Evolution path: drawn dashed, only shown in "Designed for". */
  designed?: boolean;
  what: string;
  why: string;
  settings: string[];
  links: Link[];
}

export interface DEdge {
  id: string;
  from: string;
  to: string;
  /** Short word drawn on the arrow; the full sentence is `note`. */
  label?: string;
  note: string;
  dashed?: boolean;
}

export const GROUPS = [
  { id: 'request', title: 'Request path' },
  { id: 'data', title: 'Data and export' },
  { id: 'ops', title: 'Alarms' },
  { id: 'deploy', title: 'Deploy path' },
  { id: 'designed', title: 'Designed for, not built' },
];

// Canvas geometry (px). Nodes are real buttons placed over an SVG of arrows.
export const NODE_W = 120;
export const NODE_H = 64;
export const X0 = 8;
export const COL = 188;
export const Y0 = 10;
export const ROW = 108;
export const CANVAS_W = X0 * 2 + COL * 4 + NODE_W;
export const CANVAS_H = Y0 * 2 + ROW * 5 + NODE_H;
export const BANDS = [{ x: 0, y: 190, w: 506, h: 218, label: 'Deploy path: GitHub to AWS' }];

export const NODES: DNode[] = [
  {
    id: 'browser', label: 'Browser', group: 'request', kind: 'request', col: 0, row: 1,
    what: 'The React 19 web app, built with Vite. It keeps only the session ID in localStorage (key rq.sessionId); the server is the source of truth.',
    why: 'A refresh must not lose anything, so nothing important lives in the browser. The app talks to one origin only, so there is no CORS.',
    settings: [
      'No third-party scripts, fonts or analytics; the typeface is bundled',
      'Retries only network errors, timeouts and 502/503/504, at most twice (safe because writes are idempotent)',
      'Keeps the selected answer and offers Retry when the network fails',
    ],
    links: [{ label: 'ADR: one origin, no CORS', href: adr('cloudfront-single-domain-csp.md') }],
  },
  {
    id: 'mobile', label: 'Phone app', title: 'Mobile app (React Native, Expo)', group: 'request', kind: 'request', col: 0, row: 0,
    what: 'The same quiz as a React Native app built with Expo (mobile/). It keeps only the session ID on the device (AsyncStorage, key rq.sessionId) and resumes after the app is closed.',
    why: 'A second client on the same contract: it uses the same generated API client as the web app, so the two cannot disagree about the API.',
    settings: [
      'Calls the same address as the browser, for /v1/* only',
      'The same resilience rules: idempotent start, expected versions, retry that keeps the selection',
      'The FHIR record opens the phone\'s share sheet instead of a download',
      'Checked by type checking and bundling; not built in CI',
    ],
    links: [{ label: 'Architecture', href: doc('ARCHITECTURE.md') }],
  },
  {
    id: 'cloudfront', label: 'CloudFront', group: 'request', kind: 'request', col: 1, row: 1,
    what: 'The single public entry point at quiz.mickovski.com. It serves the static site and forwards /v1/* and /healthz to the HTTP API.',
    why: 'One origin means no CORS, TLS ends at the edge, and a WAF could later be attached in one place.',
    settings: [
      'Redirects HTTP to HTTPS; TLS 1.2 or newer on the custom domain',
      'Adds HSTS (2 years, include subdomains), nosniff, X-Frame-Options DENY and a referrer policy',
      "Content security policy allows only the site's own origin (frame-ancestors 'none')",
      'API responses are Cache-Control: no-store',
      'The Cloudflare DNS record is DNS-only, not proxied, so nothing can inject scripts',
    ],
    links: [{ label: 'ADR: CloudFront as the single origin', href: adr('cloudfront-single-domain-csp.md') }],
  },
  {
    id: 's3web', label: 'S3 site', title: 'S3 web bucket', group: 'request', kind: 'data', col: 2, row: 0,
    what: 'A private bucket holding the built web app. CloudFront reads it through Origin Access Control; nothing else can.',
    why: 'Static hosting costs nothing while nobody visits, and there is no server to patch.',
    settings: [
      'Refuses plain HTTP',
      'Hashed asset files are cached for a year (immutable); index.html is uploaded last and always revalidated',
      'Any path without a file extension is served as /index.html by a small CloudFront function, so /rundown works',
    ],
    links: [{ label: 'ADR: CloudFront as the single origin', href: adr('cloudfront-single-domain-csp.md') }],
  },
  {
    id: 'apigw', label: 'API Gateway', title: 'API Gateway (HTTP API)', group: 'request', kind: 'request', col: 2, row: 1,
    what: 'An HTTP API in front of the Lambda, with a single catch-all route.',
    why: 'It gives throttling as abuse protection today and a path to a JWT authorizer with Cognito later. A Lambda Function URL would offer neither.',
    settings: [
      'Throttling: 50 requests per second, burst 100 (ThrottlingRateLimit and ThrottlingBurstLimit)',
      'Access logs record the route pattern, never the path or the client IP',
    ],
    links: [{ label: 'ADR: HTTP API over a Function URL', href: adr('http-api-over-function-url.md') }],
  },
  {
    id: 'lambda', label: 'Lambda API', title: 'Lambda: API (Go)', group: 'request', kind: 'request', col: 3, row: 1,
    what: 'One Go function with an internal router. The same handler runs as a plain HTTP server on a laptop.',
    why: 'One function means one shared pool of warm instances, fewer cold starts and simpler infrastructure.',
    settings: [
      'provided.al2023, arm64, 128 MB (measured: ~4.7 ms warm at any size; DynamoDB connection primed during init)',
      'Least-privilege role: GetItem, PutItem and ConditionCheckItem on the one table, and the key only through DynamoDB',
      'X-Ray tracing on; logs kept 14 days; structured logs hold an 8-character hash of the session ID, never a body',
      'The new-account concurrency cap of 10 is confirmed and deliberately not raised',
    ],
    links: [
      { label: 'ADR: one Lambda, internal router', href: adr('one-lambda-internal-router.md') },
      { label: 'ADR: not raising the concurrency cap', href: adr('not-raising-the-lambda-concurrency-cap.md') },
    ],
  },
  {
    id: 'ddb', label: 'DynamoDB', title: 'DynamoDB sessions table', group: 'data', kind: 'data', col: 3, row: 2,
    what: 'One table, partition key pk. A session is one item (SESSION#id) holding versions, answers, status and the frozen result; idempotency keys are separate items (IDEMP#key).',
    why: 'One small self-contained record per session, written whole by one client at a time. Conditional writes give safe concurrency, TTL gives expiry, on-demand billing means an idle table is free.',
    settings: [
      'Every write is a conditional PutItem: version = expected',
      'Strongly consistent reads; on-demand capacity',
      'A session lives 30 days after its last write (TTL), and the service also checks expiry itself',
      'Point-in-time recovery on (35 days), deletion protection, Retain policy',
      'Encrypted with the customer-managed KMS key; Streams on',
    ],
    links: [
      { label: 'ADR: one item, optimistic locking', href: adr('dynamodb-single-item-optimistic-locking.md') },
      { label: 'ADR: 30-day retention', href: adr('retention-ttl-and-service-side-expiry.md') },
    ],
  },
  {
    id: 'kms', label: 'KMS key', title: 'KMS customer-managed key', group: 'data', kind: 'data', col: 4, row: 2,
    what: 'One customer-managed key that encrypts the sessions table and the export bucket.',
    why: 'You control and can audit the key, and its policy can be narrower than the default one.',
    settings: [
      'The key policy lets the account use it only through DynamoDB or S3',
      'Rotates yearly; retained if the stack is deleted',
      'About $1 a month, the main fixed cost of an idle stack',
    ],
    links: [{ label: 'ADR: a customer-managed key', href: adr('customer-managed-kms-key.md') }],
  },
  {
    id: 'streams', label: 'DynamoDB Streams', group: 'data', kind: 'data', col: 3, row: 3,
    what: 'The table\'s change stream. Event filtering lets only completed sessions through.',
    why: 'The hand-off to a record system is built, not only described, and the quiz path never waits for it.',
    settings: ['Batch size 10', 'Bisect the batch on error', '3 retries, then the failed batch goes to the dead-letter queue'],
    links: [{ label: 'ADR: FHIR at the boundaries, plus an exporter', href: adr('fhir-at-the-boundaries-and-exporter.md') }],
  },
  {
    id: 'exporter', label: 'Exporter Lambda', title: 'Lambda: FHIR exporter (Go)', group: 'data', kind: 'request', col: 3, row: 4,
    what: 'Turns each completed session into a FHIR R4 QuestionnaireResponse and writes it to the export bucket.',
    why: 'It uses the same mapping code as the API download, so the files the HL7 validator checks in CI are the files it writes.',
    settings: [
      'provided.al2023, arm64, 256 MB, X-Ray tracing on',
      'Writes under responses/ using the full SHA-256 of the session ID, never the ID itself',
      'Role: read the stream, write under responses/, use the key through S3, send to its queue',
    ],
    links: [{ label: 'ADR: FHIR at the boundaries, plus an exporter', href: adr('fhir-at-the-boundaries-and-exporter.md') }],
  },
  {
    id: 's3exp', label: 'S3 export', title: 'S3 export bucket', group: 'data', kind: 'data', col: 4, row: 4,
    what: 'An encrypted private bucket of FHIR QuestionnaireResponse files.',
    why: 'A file drop that an EMR adapter could read later. Nothing reads it today, and the pipeline role deliberately cannot.',
    settings: ['SSE-KMS with the customer-managed key', 'Private, TLS-only, versioned', '30-day expiry, matching the retention promise'],
    links: [{ label: 'ADR: FHIR at the boundaries, plus an exporter', href: adr('fhir-at-the-boundaries-and-exporter.md') }],
  },
  {
    id: 'dlq', label: 'SQS DLQ', title: 'SQS dead-letter queue', group: 'data', kind: 'data', col: 2, row: 4,
    what: 'Where an export lands after it has failed all its retries.',
    why: 'A failed export is never silently dropped, and a message in the queue raises an alarm.',
    settings: ['Retention 14 days', 'An alarm fires when the queue is not empty'],
    links: [{ label: 'ADR: FHIR at the boundaries, plus an exporter', href: adr('fhir-at-the-boundaries-and-exporter.md') }],
  },
  {
    id: 'alarms', label: 'Alarms', title: 'CloudWatch alarms', group: 'ops', kind: 'ops', col: 2, row: 5,
    what: 'CloudWatch alarms on the API (5xx), on function errors and throttles, and on the dead-letter queue not being empty. The API function\'s alarms are in the template too; the diagram draws only the export path to keep the arrows readable.',
    why: 'Nobody watches a quiet system, so the system tells the operator when something is wrong, including when the Lambda cap throttles.',
    settings: ['5xx, errors, throttles, DLQ not empty', 'Logs go to CloudWatch with 14-day retention'],
    links: [{ label: 'Architecture', href: doc('ARCHITECTURE.md') }],
  },
  {
    id: 'sns', label: 'SNS topic', group: 'ops', kind: 'ops', col: 1, row: 5,
    what: 'The topic every alarm publishes to.',
    why: 'One place to subscribe an email now and a pager later. It holds no personal data, so it does not need a KMS key.',
    settings: ['Not KMS-encrypted: CloudWatch alarms cannot publish to a topic using the AWS-managed key, and the messages hold no personal data'],
    links: [{ label: 'Architecture', href: doc('ARCHITECTURE.md') }],
  },
  {
    id: 'email', label: 'Email', group: 'ops', kind: 'ops', col: 0, row: 5,
    what: 'The inbox the alarm topic is subscribed to.',
    why: 'The simplest notification that costs nothing.',
    settings: ['One subscription on the SNS topic'],
    links: [{ label: 'Architecture', href: doc('ARCHITECTURE.md') }],
  },
  {
    id: 'gh', label: 'GitHub Actions', group: 'deploy', kind: 'deploy', col: 0, row: 2,
    what: 'The pipeline: it runs on every pull request and every push to main, and deploys only on a push to main.',
    why: 'Every change is checked the same way, and the tested build is the build that ships.',
    settings: [
      'Jobs: backend, integration, fhir, template and web, then deploy',
      'Deploys are limited to the production environment, which only accepts main',
      'No AWS keys exist in GitHub',
    ],
    links: [{ label: 'ADR: keyless deploys', href: adr('keyless-oidc-role-split.md') }],
  },
  {
    id: 'oidc', label: 'OIDC token', title: 'GitHub OIDC token', group: 'deploy', kind: 'deploy', col: 1, row: 2,
    what: 'A short-lived identity token that GitHub issues to the running job and AWS verifies.',
    why: 'It replaces a stored access key: there is no long-lived secret to leak.',
    settings: [
      'The trust requires the subject ...:environment:production, so a pull request, a fork or any other job is refused',
      'The subject names the repository and owner by numeric ID (owner@id/repo@id), so a repository re-created under the same name cannot inherit the trust',
    ],
    links: [{ label: 'ADR: keyless deploys', href: adr('keyless-oidc-role-split.md') }],
  },
  {
    id: 'deploy', label: 'Deploy role', group: 'deploy', kind: 'deploy', col: 2, row: 2,
    what: 'The role the pipeline assumes with its OIDC token.',
    why: 'It is deliberately small: GitHub never creates resources itself.',
    settings: ['Can only ask CloudFormation to deploy one named stack and pass one role to it', 'Lives in a small bootstrap stack deployed once by hand'],
    links: [{ label: 'ADR: keyless deploys', href: adr('keyless-oidc-role-split.md') }],
  },
  {
    id: 'cfn', label: 'Execution role', title: 'CloudFormation execution role', group: 'deploy', kind: 'deploy', col: 2, row: 3,
    what: 'The role CloudFormation itself uses to create and update the resources (CfnExecutionRole).',
    why: 'Splitting it from the deploy role means the identity GitHub can assume holds almost no power.',
    settings: [
      'May create resources only for names starting with recovery-quiz-',
      'Allowed to expand the SAM transform itself, and to use the key through DynamoDB (both learned from the first deploy)',
    ],
    links: [{ label: 'ADR: keyless deploys', href: adr('keyless-oidc-role-split.md') }],
  },
  // ---- Designed for (the evolution path), drawn dashed --------------------------------
  {
    id: 'waf', label: 'WAF', title: 'WAF in front of CloudFront', group: 'designed', kind: 'request', col: 1, row: 0, designed: true,
    what: 'A web application firewall attached to the CloudFront distribution.',
    why: 'This is what the single-domain design is for: one attachment point.',
    settings: ['Not built. The README states there is no WAF today.'],
    links: [{ label: 'README: evolution path', href: readme('#evolution-path') }],
  },
  {
    id: 'cognito', label: 'Cognito + JWT', title: 'Amazon Cognito and the JWT authorizer', group: 'designed', kind: 'request', col: 3, row: 0, designed: true,
    what: 'Accounts that claim an anonymous session. The HTTP API\'s JWT authorizer would check the token before the Lambda runs.',
    why: 'The session ID stops being the only credential, and it opens longitudinal use.',
    settings: ['Not built. The quiz is anonymous by design today.'],
    links: [
      { label: 'ADR: anonymous by design', href: adr('anonymous-by-design.md') },
      { label: 'README: evolution path', href: readme('#evolution-path') },
    ],
  },
  {
    id: 'weekly', label: 'Weekly loop', group: 'designed', kind: 'request', col: 4, row: 0, designed: true,
    what: 'Comparing a person\'s result from week to week.',
    why: 'It needs accounts first, and then a comparable measure: anchor items, common-item comparison, path stability or IRT calibration.',
    settings: ['Not built. Considered and deliberately left out while sessions are anonymous.'],
    links: [{ label: 'README: evolution path', href: readme('#evolution-path') }],
  },
  {
    id: 'lab', label: 'Lab ingestion', group: 'designed', kind: 'request', col: 4, row: 1, designed: true,
    what: 'An adapter that turns lab results (typically HL7 v2 or FHIR Observations) into inputs the engine can use.',
    why: 'The same ports-and-adapters pattern as the exporter, in the other direction.',
    settings: ['Not built.'],
    links: [{ label: 'README: evolution path', href: readme('#evolution-path') }],
  },
  {
    id: 'emr', label: 'EMR adapter', title: 'EMR adapter (FHIR, HL7 v2 or vendor API)', group: 'designed', kind: 'data', col: 3, row: 5, designed: true,
    what: 'A RecordSink adapter that sends the export to a real EMR: a FHIR API, HL7 v2 messaging or a vendor API, whichever the EMR offers.',
    why: 'The mapping layer already exists; only the sink changes. A QuestionnaireResponse needs a subject once there is an identity to put in it.',
    settings: ['Not built. Today the exporter is a file drop to S3.'],
    links: [
      { label: 'ADR: FHIR at the boundaries, plus an exporter', href: adr('fhir-at-the-boundaries-and-exporter.md') },
      { label: 'README: evolution path', href: readme('#evolution-path') },
    ],
  },
];

export const EDGES: DEdge[] = [
  { id: 'browser-cloudfront', from: 'browser', to: 'cloudfront', label: 'HTTPS', note: 'Every request goes over HTTPS to one origin.' },
  { id: 'mobile-cloudfront', from: 'mobile', to: 'cloudfront', label: '/v1/*', note: 'The phone app calls the same address, for the API only.' },
  { id: 'cloudfront-s3web', from: 'cloudfront', to: 's3web', label: 'site', note: 'By default CloudFront serves the site from the private bucket.' },
  { id: 'cloudfront-apigw', from: 'cloudfront', to: 'apigw', label: '/v1/*', note: '/v1/* and /healthz are forwarded to the HTTP API and never cached.' },
  { id: 'apigw-lambda', from: 'apigw', to: 'lambda', note: 'The API forwards to the one Lambda, after throttling.' },
  { id: 'lambda-ddb', from: 'lambda', to: 'ddb', label: 'read, write', note: 'Strongly consistent reads, conditional writes and transactions.' },
  { id: 'ddb-streams', from: 'ddb', to: 'streams', note: 'Every change appears on the stream.' },
  { id: 'streams-exporter', from: 'streams', to: 'exporter', note: 'Only completed sessions trigger the exporter.' },
  { id: 'exporter-s3exp', from: 'exporter', to: 's3exp', label: 'writes', note: 'It writes the FHIR QuestionnaireResponse to the export bucket.' },
  { id: 'exporter-dlq', from: 'exporter', to: 'dlq', label: 'failed', note: 'A batch that failed all its retries goes to the dead-letter queue.' },
  { id: 'kms-ddb', from: 'kms', to: 'ddb', label: 'encrypts', note: 'The key encrypts the sessions table.', dashed: true },
  { id: 'kms-s3exp', from: 'kms', to: 's3exp', label: 'encrypts', note: 'The same key encrypts the export bucket.', dashed: true },
  { id: 'dlq-alarms', from: 'dlq', to: 'alarms', note: 'A message in the queue raises an alarm.', dashed: true },
  { id: 'exporter-alarms', from: 'exporter', to: 'alarms', note: 'Exporter errors and throttles raise an alarm.', dashed: true },
  { id: 'alarms-sns', from: 'alarms', to: 'sns', note: 'Alarms publish to the topic.' },
  { id: 'sns-email', from: 'sns', to: 'email', note: 'The topic emails the operator.' },
  { id: 'gh-oidc', from: 'gh', to: 'oidc', label: 'token', note: 'The deploy job asks GitHub for a short-lived OIDC token.' },
  { id: 'oidc-deploy', from: 'oidc', to: 'deploy', label: 'assumes', note: 'AWS accepts the token only for the production environment and assumes the deploy role.' },
  { id: 'deploy-cfn', from: 'deploy', to: 'cfn', label: 'passes', note: 'The deploy role may only start the one stack and pass this one role to CloudFormation.' },
  // designed
  { id: 'waf-cloudfront', from: 'waf', to: 'cloudfront', label: 'filters', note: 'The WAF would inspect traffic at the single entry point.', dashed: true },
  { id: 'cognito-apigw', from: 'cognito', to: 'apigw', label: 'JWT', note: 'The JWT authorizer would check the token before the Lambda runs.', dashed: true },
  { id: 'cognito-weekly', from: 'cognito', to: 'weekly', note: 'A weekly loop needs a signed-in identity.', dashed: true },
  { id: 'lab-lambda', from: 'lab', to: 'lambda', label: 'inputs', note: 'Lab results would arrive as inputs the engine can use.', dashed: true },
  { id: 'exporter-emr', from: 'exporter', to: 'emr', label: 'sink', note: 'The same export event would feed a RecordSink adapter.', dashed: true },
];

export interface Step {
  title: string;
  text: string;
  nodes: string[];
  edges: string[];
}

export const STEPS: Step[] = [
  {
    title: 'Tap an answer',
    text: 'The app sends PUT /v1/sessions/{id}/answers/{linkId} with the chosen answer and expectedVersion, the version of the session it last saw. The option locks while the request is in flight, so a double tap sends nothing.',
    nodes: ['browser'],
    edges: [],
  },
  {
    title: 'Through CloudFront',
    text: 'CloudFront receives it. The path starts with /v1/, so it is forwarded to the API origin and never cached. The page itself came from the private bucket, and the browser still sees one origin.',
    nodes: ['browser', 'cloudfront'],
    edges: ['browser-cloudfront'],
  },
  {
    title: 'Through API Gateway',
    text: 'The HTTP API is the abuse protection: 50 requests per second, burst 100. The access log records the route pattern, not the path.',
    nodes: ['cloudfront', 'apigw'],
    edges: ['cloudfront-apigw'],
  },
  {
    title: 'Lambda validates and plans',
    text: 'Lambda reads the session (strongly consistent) and checks, in order: unknown 404, expired 410, completed 409, identical answer (no-op 200), stale version 409, invalid answer 422. If the answer is valid, the engine re-plans the path from the new answers.',
    nodes: ['apigw', 'lambda'],
    edges: ['apigw-lambda'],
  },
  {
    title: 'Conditional write',
    text: 'One PutItem of the whole item with the condition version = expectedVersion, writing version n+1. Two racing writers cannot both win: the loser gets ConditionalCheckFailed, and Lambda answers 409 with the current state.',
    nodes: ['lambda', 'ddb'],
    edges: ['lambda-ddb'],
  },
  {
    title: 'The new state comes back',
    text: 'The 200 response carries the new state (the answers so far, the progress, the next question and version n+1) back along the same route: Lambda, API Gateway, CloudFront, browser.',
    nodes: ['ddb', 'lambda', 'apigw', 'cloudfront', 'browser'],
    edges: [],
  },
  {
    title: 'The next question',
    text: 'The app shows the next question. After the twelfth answer, POST .../complete scores the quiz and freezes the result.',
    nodes: ['browser'],
    edges: [],
  },
];

export const BRANCHES = [
  {
    title: 'Identical retry: a no-op 200',
    text: 'If the response was lost and the app retries, the answer already stored is the same one. That check comes before the version check, so nothing is written, the version stays, and the retry gets the saved state, not a conflict.',
  },
  {
    title: 'Stale version: 409, adopted silently',
    text: 'If another tab saved first, the version no longer matches. The server answers 409 version_conflict with the current state attached, and the web app adopts that state without showing an error.',
  },
  {
    title: 'Expired: 410',
    text: 'A session lives 30 days after its last write. DynamoDB deletes lazily, so the service checks expiry itself and answers 410 session_expired. The app clears the stored ID and shows a calm message.',
  },
];
