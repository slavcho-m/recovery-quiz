import { REPO } from '../diagram/archData';
import common from '../rundown.module.css';
import styles from './JourneySection.module.css';
import { ExternalLink, Section } from '../shared';

interface Phase {
  title: string;
  lead: string;
  points: string[];
}

const PHASES: Phase[] = [
  {
    title: 'The brief',
    lead: 'A take-home: a web quiz on training and recovery with 8 to 12 questions, Go on AWS Lambda, serverless, infrastructure as code, resilience, tests and a README with a HIPAA section.',
    points: [
      'At least one conditional question, a 0-100 score with per-domain scores, and 2 to 3 suggestions that can be traced to the answers.',
      'Resilience named explicitly: refresh, double submit and invalid input.',
    ],
  },
  {
    title: 'Stages and research',
    lead: 'Eight stages were defined, and four research passes ran, every claim sourced and labelled by evidence strength.',
    points: [
      'The stack follows from the design, not the other way round.',
      'No published evidence supports a particular weighting of sleep, training, wellbeing and stress, so research instruments use equal weights.',
      'Most validated questionnaires are copyrighted; only WHO-5 is openly licensed. ACWR is heavily criticised and needs daily data.',
      'Only sleep duration (7+ hours) and sleep regularity are strong enough to anchor a band.',
    ],
  },
  {
    title: 'Design: scoring, system and backend',
    lead: 'Three pure parts with no I/O (definition, flow engine, scoring), then the system around them.',
    points: [
      'Versioned, FHIR-shaped questionnaire JSON checked by a validator; equal weights held as data; integer arithmetic with one rounding.',
      'Fully serverless: one Lambda with an internal router, an HTTP API in front, DynamoDB on demand with one item per session and optimistic locking.',
      'The hand-off to a record is built, not only described: Streams to an exporter Lambda to an encrypted bucket.',
      'Ports and adapters: the domain imports nothing from the infrastructure. Retention is 30 days after the last activity.',
    ],
  },
  {
    title: 'The cloud and the pipeline, planned',
    lead: 'Infrastructure as code with SAM, a single domain through CloudFront, and a keyless pipeline.',
    points: [
      'A plain IAM user, not Organizations or Identity Center, because the console warned that an organization would move the account off the Free plan and expire the credits.',
      'CloudFront serves the app and forwards /v1/*, so there is no CORS, and a WAF could be added in one place.',
      "GitHub authenticates to AWS with short-lived OIDC tokens, and only the repository's production environment may assume the deploy role.",
    ],
  },
  {
    title: 'The first question bank, and why it was rejected',
    lead: 'Bank v1 had 10 fixed base questions plus up to 2 follow-ups. It was reviewed and rejected: 10 of every 12 questions were identical for everyone, so the branching barely showed.',
    points: [
      'The repository became one monorepo under a personal account, and the first build card went to the development pipeline with tests first.',
      'Two refinements while briefing: path bounds proven structurally instead of by enumeration, and answered follow-ups pinned so an answer never silently disappears.',
    ],
  },
  {
    title: 'Rethinking the question flow',
    lead: 'Bank v2: a fixed length of exactly 12 for everyone. Four openers, then a two-question deep-dive per area chosen by the answers, weakest area first.',
    points: [
      'Every area always has exactly three scored questions and scores are normalised, so nobody scores higher or lower by being asked fewer or more.',
      '6 sequences per area, 1,296 distinct question sets, millions of answer paths.',
      'Exactly 12 became a structural guarantee: the validator proves a guaranteed depth of 2 and caps it at 2.',
      'Week-to-week comparability was considered and deliberately not built: sessions are anonymous.',
    ],
  },
  {
    title: 'Building it',
    lead: 'Small, sequential cards through my development pipeline, each reviewed before the next.',
    points: [
      'Review caught real issues: a retried answer after a lost response returned a conflict instead of the saved state (fixed: identical answers are checked before the version); the HL7 validator found response items in path order instead of questionnaire order.',
      'I verified the Docker Compose stack, idempotent replay against DynamoDB Local and the integration tests myself.',
      'The web design, "Soft structure" (sand and sage, Figtree, a score ring), was chosen and refined on the real UI.',
      'The Lambda concurrency cap of 10 was found on the new account and deliberately not raised.',
    ],
  },
  {
    title: 'The first deploy: four lessons',
    lead: 'Four things only a real deploy could reveal, each diagnosed from evidence rather than guessed.',
    points: [
      'The CloudFormation role must be allowed to expand the SAM transform itself, plus KMS grants for a table encrypted with our key.',
      'samconfig.toml pointed the deploy at the source template, so the package held Go source instead of the binary (Runtime.InvalidEntrypoint).',
      'A job with an environment gets an OIDC subject naming the environment, not the branch.',
      "CloudTrail showed GitHub's real subject carries immutable numeric IDs, which is stronger to trust.",
    ],
  },
  {
    title: 'Finishing',
    lead: 'The FHIR exporter (Streams to Lambda to encrypted S3, with a dead-letter queue and an alarm), the documentation, this page, and a React Native (Expo) app on the same typed API client.',
    points: ['Everything on this page is taken from the README, the decision records and the code.'],
  },
];

export function JourneySection() {
  return (
    <Section id="journey" number={10} title="The journey" summary="How it was planned, researched and built, including the dead ends. Open a phase to read it.">
      <ol className={styles.timeline}>
        {PHASES.map((p, i) => (
          <li key={p.title} className={common.timelineItem}>
            <details className={styles.details}>
              <summary>
                <span className={styles.phaseNo} aria-hidden="true">{i + 1}</span>
                <span className={styles.phaseTitle}>{p.title}</span>
              </summary>
              <p>{p.lead}</p>
              <ul className={common.plainList}>{p.points.map((x) => <li key={x}>{x}</li>)}</ul>
            </details>
          </li>
        ))}
      </ol>
      <div className={common.callout}>
        <h3 className={common.h4}>How it was built</h3>
        <p>
          I set the direction, made the decisions and reviewed the work. The research and the implementation ran through the development pipeline in my home lab: AI agents working to my specifications, with reviews and tests at each step, and my own checks on the Docker stack, the integration tests and the live site. The decisions are recorded in the <ExternalLink href={`${REPO}/blob/main/docs/adr/README.md`}>ADRs</ExternalLink>, and the order in which things happened, including the dead ends, is in <ExternalLink href={`${REPO}/blob/main/docs/JOURNEY.md`}>docs/JOURNEY.md</ExternalLink>.
        </p>
      </div>
    </Section>
  );
}
