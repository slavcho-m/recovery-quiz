import { useEffect, useRef, useState } from 'react';
import type { RefObject } from 'react';
import btn from '../../../shared/ui/buttons.module.css';
import { Disclaimer } from '../components/Disclaimer';
import { ScoreRing } from '../components/ScoreRing';
import styles from './StartScreen.module.css';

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

const PHONE = '(max-width: 599px)';

/**
 * True on a phone once the main Start button has scrolled out of view, so a
 * slim sticky Start can take over. Without IntersectionObserver or matchMedia
 * (tests, old browsers) it stays false and the page simply has one button.
 */
function useStickyStart(target: RefObject<HTMLElement | null>): boolean {
  const [show, setShow] = useState(false);
  useEffect(() => {
    const el = target.current;
    if (!el || typeof IntersectionObserver !== 'function' || typeof window.matchMedia !== 'function') return;
    const phone = window.matchMedia(PHONE);
    let visible = true;
    const update = () => setShow(phone.matches && !visible);
    const io = new IntersectionObserver(([entry]) => {
      visible = entry?.isIntersecting ?? true;
      update();
    });
    io.observe(el);
    phone.addEventListener('change', update);
    return () => {
      io.disconnect();
      phone.removeEventListener('change', update);
    };
  }, [target]);
  return show;
}

function Check() {
  return (
    <svg className={styles.icon} viewBox="0 0 24 24" aria-hidden="true" focusable="false">
      <path d="M5 12.5l4.5 4.5L19 7.5" />
    </svg>
  );
}

export function StartScreen({ pending, onStart }: { pending: boolean; onStart: () => void }) {
  const actions = useRef<HTMLDivElement>(null);
  const sticky = useStickyStart(actions);

  // Starting is a round trip (the server creates the session and picks the first question): the
  // screen slides out on the tap and the first question slides in when it is ready. A failed start
  // brings it back with the error.
  const [leaving, setLeaving] = useState(false);
  useEffect(() => {
    if (!pending) setLeaving(false);
  }, [pending]);
  const start = () => {
    if (pending) return;
    setLeaving(true);
    onStart();
  };

  return (
    <section className={`${styles.start} ${leaving ? styles.leave : ''}`} aria-labelledby="start-title" data-wide data-sticky={sticky || undefined}>
      <div className={styles.intro}>
        <h1 id="start-title" className={styles.title}>How recovered are you this week?</h1>
        <p className={styles.lead}>12 questions on sleep, training, wellbeing and stress, and a score that shows where you stand and what to try next.</p>
        <div ref={actions} className={styles.actions}>
          <button type="button" className={`${btn.primary} ${styles.startButton}`} onClick={start}>Start</button>
          <p className={styles.reassure}>
            <span>About 2 minutes</span>
            <span>Anonymous</span>
            <span>Not medical advice</span>
          </p>
        </div>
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
              <Check />
              {t}
            </li>
          ))}
        </ul>
      </figure>

      <Disclaimer className={styles.disclaimer} />

      <p className={styles.footer}>
        <a className={styles.how} href="/rundown">How this was built</a>
      </p>

      {sticky && (
        <div className={styles.stickyBar}>
          <button type="button" className={`${btn.primary} ${styles.startButton}`} onClick={start}>Start</button>
        </div>
      )}
    </section>
  );
}
