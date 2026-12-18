import { Section } from './shared';
import styles from './rundown.module.css';
import { BANDS, decimal, show, worked } from './scoring';
import { domainName } from './questions';

export function ScoringSection() {
  const w = worked();
  return (
    <Section id="scoring" number={5} title="Scoring, with a real example" summary="One of the golden test results, taken apart: points, exact fractions, a single rounding, the overall score and the band.">
      <ol className={styles.flowRow}>
        <li><strong>Points</strong><span>Each answer is worth 0 to 4. Each area has three questions, so 12 points at most.</span></li>
        <li><strong>Exact fraction</strong><span>100 &times; points &divide; 12, kept as a fraction, never as a decimal.</span></li>
        <li><strong>One rounding</strong><span>Each number you see is rounded once, half up.</span></li>
        <li><strong>Overall</strong><span>The mean of the exact area scores, not of the rounded ones.</span></li>
        <li><strong>Band</strong><span>The rounded overall score picks the label.</span></li>
      </ol>

      <h3 className={styles.h3}>The example: the &quot;high stress&quot; persona</h3>
      <div className={styles.tableWrap} role="region" aria-label="Worked example table" tabIndex={0}>
        <table className={styles.table}>
          <caption className={styles.srOnly}>Area scores for the worked example</caption>
          <thead>
            <tr><th scope="col">Area</th><th scope="col">Points</th><th scope="col">Exact score</th><th scope="col">Shown</th></tr>
          </thead>
          <tbody>
            {w.rows.map((r) => (
              <tr key={r.domain}>
                <th scope="row">{domainName(r.domain)}</th>
                <td>{r.points} of {r.max}</td>
                <td>100 &times; {r.points}/{r.max} = {show(r.exact)}{r.exact.d === 1n ? '' : ` (${decimal(r.exact)}\u2026)`}</td>
                <td><strong>{r.shown}</strong></td>
              </tr>
            ))}
          </tbody>
          <tfoot>
            <tr>
              <th scope="row">Overall</th>
              <td colSpan={2}>({w.rows.map((r) => show(r.exact)).join(' + ')}) &divide; {w.weightSum} = {show(w.overallExact)} ({decimal(w.overallExact)}&hellip;)</td>
              <td><strong>{w.overall}</strong></td>
            </tr>
          </tfoot>
        </table>
      </div>
      <p className={styles.callout}>
        Band: <strong>{w.band}</strong>. The bands are 80 and above, 60 to 79, 40 to 59 and below 40: {BANDS.map((b) => `${b.label} (${b.min}+)`).join(', ')}. The edges are design choices, not evidence.
      </p>

      <h3 className={styles.h3}>Two of its suggestions</h3>
      <ul className={styles.cards}>
        {w.suggestions.slice(0, 2).map((s) => (
          <li key={s.ruleId} className={styles.card}>
            <p className={styles.qid}><code>{s.ruleId}</code></p>
            <p>{s.text}</p>
            <p className={styles.because}>
              Because you answered:
            </p>
            <ul className={styles.plainList}>
              {s.triggeredBy.map((t) => <li key={t.linkId}>{t.questionText} <strong>{t.answerDisplay}</strong></li>)}
            </ul>
          </li>
        ))}
      </ul>

      <h3 className={styles.h3}>Why integers and exact fractions</h3>
      <p>
        Floating-point numbers can give a different last digit on a different machine or in a different order of addition, and a half-point on the edge of a band would then flip the label. Integer points and exact fractions (<code>math/big</code> in the Go service) give the same result on any machine, every time. Every stored result also keeps the questionnaire and scoring versions and a per-question breakdown, so it can be re-scored and audited.
      </p>
    </Section>
  );
}
