import { useState } from 'react';
import { DISCLAIMER } from '../labels';
import btn from '../../../shared/ui/buttons.module.css';
import { ScoreRing } from '../components/ScoreRing';
import styles from './StartScreen.module.css';

/** Small line icons, inline so the CSP (img-src 'self') and the no-third-party rule hold. */
const Icon = {
  list: <path d="M8 6h12M8 12h12M8 18h12M4 6h.01M4 12h.01M4 18h.01" />,
  clock: (
    <>
      <circle cx="12" cy="12" r="8.5" />
      <path d="M12 7.5V12l3 2" />
    </>
  ),
  user: (
    <>
      <circle cx="12" cy="8" r="3.5" />
      <path d="M5 20c.8-3.5 3.6-5.5 7-5.5s6.2 2 7 5.5" />
    </>
  ),
  lock: (
    <>
      <rect x="5" y="10.5" width="14" height="9.5" rx="2" />
      <path d="M8.5 10.5V8a3.5 3.5 0 0 1 7 0v2.5" />
    </>
  ),
  check: <path d="M5 12.5l4.5 4.5L19 7.5" />,
};

function Glyph({ name }: { name: keyof typeof Icon }) {
  return (
    <svg className={styles.icon} viewBox="0 0 24 24" aria-hidden="true" focusable="false">
      {Icon[name]}
    </svg>
  );
}

const FACTS: { icon: keyof typeof Icon; text: string }[] = [
  { icon: 'list', text: '12 questions' },
  { icon: 'clock', text: 'About 2 minutes' },
  { icon: 'user', text: 'No sign-up' },
  { icon: 'lock', text: 'Anonymous' },
];

/** The example on the right is illustrative, and says so: real results come only from answers. */
const EXAMPLE = [
  { area: 'Sleep', score: 58 },
  { area: 'Training', score: 83 },
  { area: 'Wellbeing', score: 75 },
  { area: 'Stress', score: 67 },
];

const YOU_GET = [
  'A score from 0 to 100, and one for each area',
  'Two or three tips, each showing the answers behind it',
  'A record of your answers you can download',
];

export function StartScreen({ pending, onStart }: { pending: boolean; onStart: () => void }) {
  const [noteOpen, setNoteOpen] = useState(false);
  return (
    <section className={styles.start} aria-labelledby="start-title" data-wide>
      <div className={styles.intro}>
        <h1 id="start-title" className={styles.title}>Recovery Quiz</h1>
        <p className={styles.lead}>
          A short check of your sleep, training, wellbeing and stress, with a score that shows where you stand and what to try next.
        </p>
        <ul className={styles.facts}>
          {FACTS.map((f) => (
            <li key={f.text}>
              <Glyph name={f.icon} />
              {f.text}
            </li>
          ))}
        </ul>
        <div className={styles.actions}>
          <button type="button" className={`${btn.primary} ${styles.startButton}`} disabled={pending} onClick={onStart}>Start</button>
          <a className={styles.how} href="/rundown">How this was built</a>
        </div>
        <aside className={styles.note} aria-labelledby="disclaimer-title">
          <h2 id="disclaimer-title" className={styles.noteTitle}>Disclaimer</h2>
          <p className={styles.noteLine}>This quiz is for self-reflection only and is not medical advice.</p>
          <div id="disclaimer-full" className={styles.noteFull} hidden={!noteOpen}>
            {DISCLAIMER.map((p) => <p key={p}>{p}</p>)}
          </div>
          <button
            type="button"
            className={styles.noteToggle}
            aria-expanded={noteOpen}
            aria-controls="disclaimer-full"
            onClick={() => setNoteOpen((o) => !o)}
          >
            {noteOpen ? 'Show less' : 'Read the full disclaimer'}
          </button>
        </aside>
      </div>

      <figure className={styles.preview} aria-labelledby="preview-caption">
        <figcaption id="preview-caption" className={styles.previewLabel}>An example result</figcaption>
        <div className={styles.previewTop}>
          <ScoreRing score={71} band="Mostly recovered" />
          <div>
            <p className={styles.band}>Mostly recovered</p>
            <p className={styles.bandHint}>Yours appears after the twelfth question.</p>
          </div>
        </div>
        <ul className={styles.meters}>
          {EXAMPLE.map((m) => (
            <li key={m.area}>
              <span className={styles.meterName}>{m.area}</span>
              <span className={styles.meterTrack} aria-hidden="true">
                <span className={styles.meterFill} style={{ width: `${m.score}%` }} />
              </span>
              <span className={styles.meterValue}>{m.score}</span>
            </li>
          ))}
        </ul>
        <ul className={styles.youGet}>
          {YOU_GET.map((t) => (
            <li key={t}>
              <Glyph name="check" />
              {t}
            </li>
          ))}
        </ul>
      </figure>
    </section>
  );
}
