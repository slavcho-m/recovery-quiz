import common from '../rundown.module.css';
import styles from './ResilienceSection.module.css';
import { Section } from '../shared';

interface Row {
  name: string;
  need: string;
  how: string;
  tests: string[];
}

const ROWS: Row[] = [
  {
    name: 'Refresh',
    need: 'Brief: refreshing must not lose anything.',
    how: 'The server is the source of truth. The browser, or the phone app, keeps only the session ID. On load, GET returns the state and the next question, and the app offers "Pick up where you left off?".',
    tests: ['e2e: a refresh mid-quiz offers to resume on the same question', 'TestStartAndResume', 'TestGetAndNotFound'],
  },
  {
    name: 'Double click',
    need: 'Brief: double submit.',
    how: 'The option locks while its request is in flight, so a second tap sends nothing.',
    tests: ['e2e: a double click on an option saves once', 'App.test: a double tap sends one request'],
  },
  {
    name: 'Retry after a lost response',
    need: 'Brief: double submit.',
    how: 'An identical answer is a no-op that returns the current state. It is checked before the version, so the retry is not a conflict.',
    tests: ['TestIdenticalAnswerIsANoOp', 'TestRetryOfALostAnswerResponseIsNotAConflict', 'TestAnswerSameValueTwiceKeepsTheVersion'],
  },
  {
    name: 'Two writers (two tabs)',
    need: 'Conflicts.',
    how: 'Every write carries expectedVersion and is a conditional write (version = expected). The loser gets 409 with the current state, and the app adopts it silently.',
    tests: ['TestVersionConflictReturnsTheCurrentState', 'TestIntegrationConditionalUpdateConflict (real DynamoDB engine)', 'App.test: a 409 silently adopts the returned state'],
  },
  {
    name: 'Double start',
    need: 'Brief: double submit.',
    how: 'An Idempotency-Key plus one DynamoDB transaction: the session and the key are written together or not at all, and a parallel request with the same key replays the first session.',
    tests: ['TestStartIdempotencyKey', 'TestCreateWithKeyIsOneTransaction', 'TestIntegrationIdempotentCreateUnderConcurrency'],
  },
  {
    name: 'Double complete',
    need: 'Brief: double submit.',
    how: 'Completing a completed session returns the frozen result.',
    tests: ['TestCompleteIsIdempotentAndFreezesTheResult', 'TestCompleteAndResult'],
  },
  {
    name: 'Invalid input',
    need: 'Brief: invalid input.',
    how: 'Strict bodies: JSON only, 8 KiB cap, no unknown fields, one object. Answers are checked against the question: known, enabled, a real option. A session ID that cannot exist gets the same 404 as an unknown one.',
    tests: ['TestAnswerProblems (about 15 malformed bodies)', 'TestValidateAnswerErrorCodes', 'FuzzApply', 'TestInvalidIdempotencyKey'],
  },
  {
    name: 'Expired session',
    need: 'Expiry.',
    how: 'A session lives 30 days after its last write. DynamoDB deletes lazily, so the service checks expiry itself and answers 410. The app clears the stored ID and shows a calm message.',
    tests: ['TestExpired', 'App.test: a 410 shows the expiry screen and clears storage'],
  },
  {
    name: 'Network failure',
    need: 'Real networks.',
    how: 'The API client retries only network errors, timeouts and 502/503/504, at most twice. The app keeps the selection and offers Retry. Retries are safe because writes are idempotent.',
    tests: ['packages/api-client client.test.ts', 'App.test: offline keeps the selection and Retry recovers'],
  },
  {
    name: 'The live deployment',
    need: 'It must work where it runs.',
    how: 'After every deploy a smoke test walks a whole quiz through the public host. The pipeline is green only if the live site works.',
    tests: ['backend/cmd/smoke and its tests', 'the deploy job in ci-cd.yml'],
  },
];

export function ResilienceSection() {
  return (
    <Section id="resilience" number={6} title="What happens when things go wrong" summary="The brief named refresh, double submit and invalid input. Each one maps to a mechanism and to the tests that prove it.">
      <ul className={common.cards}>
        {ROWS.map((r) => (
          <li key={r.name} className={common.card}>
            <h3 className={common.h4}>{r.name}</h3>
            <p className={common.muted}>{r.need}</p>
            <p>{r.how}</p>
            <p className={styles.proved}>Proved by</p>
            <ul className={common.plainList}>
              {r.tests.map((t) => <li key={t}><code>{t}</code></li>)}
            </ul>
          </li>
        ))}
      </ul>
    </Section>
  );
}
