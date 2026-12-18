import type { Result } from '@rq/api-client';
import btn from './buttons.module.css';
import styles from './screen.module.css';

// TEMPORARY: W1b replaces this with the real result screen (domain scores,
// suggestions, FHIR link). It only proves the quiz completes end to end.
export function ResultPlaceholder({ result, onRestart }: { result: Result; onRestart: () => void }) {
  return (
    <section className={styles.screen} aria-labelledby="result-title">
      <h1 id="result-title" className={styles.title}>Result</h1>
      <p className={styles.meta}>Overall score: {result.overall} out of 100</p>
      <p className={styles.lead}>{result.band}</p>
      <div className={btn.row}>
        <button type="button" className={btn.primary} onClick={onRestart}>Start again</button>
      </div>
    </section>
  );
}
