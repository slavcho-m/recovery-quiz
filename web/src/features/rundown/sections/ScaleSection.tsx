import common from '../rundown.module.css';
import styles from './ScaleSection.module.css';
import { ExternalLink, Section } from '../shared';
import { adr } from '../diagram/archData';

const REQUESTS_PER_QUIZ = 14;
const SECONDS_IN_FUNCTION = 0.05;
export const LAMBDA_CAP = 10;

export interface Scenario {
  name: string;
  sessions: number;
  windowSeconds: number;
  window: string;
  /** The README's own wording for the two derived columns. */
  rps: string;
  concurrent: string;
}

export const SCENARIOS: Scenario[] = [
  { name: 'Review of the demo', sessions: 100, windowSeconds: 3600, window: '100 in an hour', rps: '0.4', concurrent: 'about 0.02' },
  { name: 'Steady use', sessions: 1000, windowSeconds: 86400, window: '1,000 a day', rps: '0.16', concurrent: 'about 0.01' },
  { name: 'Busy hour', sessions: 1000, windowSeconds: 3600, window: '1,000 in an hour', rps: '3.9', concurrent: 'about 0.2' },
  { name: 'Campaign spike', sessions: 10000, windowSeconds: 600, window: '10,000 in 10 minutes', rps: '233', concurrent: 'about 12' },
];

/** Little's law: concurrency = arrival rate x time in the function. */
export const concurrency = (s: Scenario) => ((s.sessions * REQUESTS_PER_QUIZ) / s.windowSeconds) * SECONDS_IN_FUNCTION;

const BAR_MAX = 14;

const COST = [
  ['API Gateway', '14.00'],
  ['Lambda requests', '2.80'],
  ['Lambda duration', '2.33'],
  ['DynamoDB writes', '20.00'],
  ['DynamoDB reads', '1.63'],
];

export function ScaleSection() {
  return (
    <Section id="scale" number={9} title="Scale and predictions" summary="Calculations from stated assumptions, not load-test results. The one that matters: the spike scenario would hit a Lambda quota that was confirmed on this account.">
      <p>
        One quiz is about <strong>{REQUESTS_PER_QUIZ} requests</strong> (1 start, 12 answers, 1 complete). Little&apos;s law gives the requests in flight: <code>concurrency = arrival rate &times; time in the function</code>, with an assumed average of <strong>50 ms</strong> per request. That 50 ms is deliberately pessimistic, about ten times the measured warm average of 4.7 ms, so the figures are upper estimates.
      </p>
      <div className={common.tableWrap} role="region" aria-label="Load scenarios table" tabIndex={0}>
        <table className={common.table}>
          <caption className={common.srOnly}>Load scenarios</caption>
          <thead>
            <tr><th scope="col">Scenario</th><th scope="col">Sessions</th><th scope="col">Requests per second</th><th scope="col">Concurrent executions</th></tr>
          </thead>
          <tbody>
            {SCENARIOS.map((s) => (
              <tr key={s.name}>
                <th scope="row">{s.name}</th>
                <td>{s.window}</td>
                <td>{s.rps}</td>
                <td>{s.concurrent}</td>
              </tr>
            ))}
          </tbody>
        </table>
      </div>

      <h3 className={common.h3}>Against the cap of {LAMBDA_CAP}</h3>
      <ul className={styles.bars} aria-label="Concurrent executions against the cap of 10">
        {SCENARIOS.map((s) => {
          const c = concurrency(s);
          const over = c > LAMBDA_CAP;
          return (
            <li key={s.name} className={styles.barRow}>
              <span className={styles.barName}>{s.name}</span>
              <span className={styles.barTrack} aria-hidden="true">
                <span className={`${styles.barFill} ${over ? styles.barOver : ''}`} style={{ width: `${Math.max(0.8, Math.min(100, (c / BAR_MAX) * 100))}%` }} />
                <span className={styles.barCap} style={{ left: `${(LAMBDA_CAP / BAR_MAX) * 100}%` }} />
              </span>
              <span className={common.barValue}>{s.concurrent}{over ? ': over the cap' : ''}</span>
            </li>
          );
        })}
      </ul>
      <p className={common.muted}>The vertical line is the confirmed Lambda concurrency cap of {LAMBDA_CAP}. Real arrivals are burstier than an average over the window, so treat the figures as lower bounds.</p>

      <h3 className={common.h3}>Where it breaks first</h3>
      <div className={common.cards2}>
        <div className={common.card}>
          <h4 className={common.h4}>An account quota, not the architecture</h4>
          <p>The campaign spike needs about 12 concurrent executions and the account allows <strong>10</strong>, so it <strong>would throttle</strong>. The cap is deliberately not raised for the demo (<ExternalLink href={adr('not-raising-the-lambda-concurrency-cap.md')}>ADR: concurrency cap</ExternalLink>), and the stack alarms on the function&apos;s Throttles metric.</p>
          <p><strong>Mitigation:</strong> request a quota increase to 1,000. No code change.</p>
        </div>
        <div className={common.card}>
          <h4 className={common.h4}>A second limit sits in front of it</h4>
          <p>The HTTP API throttles at <strong>50 requests per second, burst 100</strong>, as abuse protection. The spike (233 per second) would reach that before it reaches the Lambda cap.</p>
          <p><strong>Mitigation:</strong> two numbers in the template, also not code. Both limits would be raised for a real campaign.</p>
        </div>
      </div>

      <h3 className={common.h3}>Cost: an estimate</h3>
      <p className={common.callout}>
        <strong>ESTIMATE: about $39 per million sessions.</strong> A planning figure, not an invoice. It uses US East (N. Virginia) list prices from 18 Dec 2026; check the region&apos;s page before relying on it.
      </p>
      <ul className={styles.costList} aria-label="Estimated cost per million sessions, in US dollars">
        {COST.map(([k, v]) => <li key={k}><span>{k}</span><strong>${v}</strong></li>)}
      </ul>
      <p className={common.muted}>Assumed: 5 ms billed (measured 4.7 ms) at 128 MB per request; about 32 write units and 13 read units per session. DynamoDB writes and API Gateway are the two big items. Not counted: CloudFront, S3, KMS requests, CloudWatch Logs, X-Ray, data transfer and the free tiers. The fixed cost of an idle stack is dominated by the KMS key, about $1 a month.</p>
    </Section>
  );
}
