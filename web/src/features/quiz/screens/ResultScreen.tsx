import type { ApiClient, Result } from '@rq/api-client';
import { useEffect, useRef, useState } from 'react';
import type { CSSProperties, MouseEvent, ReactNode } from 'react';
import { DISCLAIMER, domainLabel } from '../labels';
import btn from '../../../shared/ui/buttons.module.css';
import styles from './ResultScreen.module.css';
import screen from './screen.module.css';
import { ScoreRing } from '../components/ScoreRing';

const COUNT_MS = 1100;

function prefersReducedMotion(): boolean {
  // No matchMedia (tests, very old browsers): show the result at once.
  return typeof window.matchMedia !== 'function' || window.matchMedia('(prefers-reduced-motion: reduce)').matches;
}

/** 0 to 1 over the count-up, eased out; 1 at once when motion is reduced. */
function useCountUp(durationMs: number): number {
  const reduce = prefersReducedMotion();
  const [progress, setProgress] = useState(reduce ? 1 : 0);
  useEffect(() => {
    if (reduce) return;
    let frame = 0;
    const start = performance.now();
    const tick = (now: number) => {
      const t = Math.min(1, (now - start) / durationMs);
      setProgress(1 - (1 - t) ** 3);
      if (t < 1) frame = requestAnimationFrame(tick);
    };
    frame = requestAnimationFrame(tick);
    return () => cancelAnimationFrame(frame);
  }, [reduce, durationMs]);
  return progress;
}

/** Staggers the entrance of each block; the CSS animation itself lives in the module. */
const delay = (ms: number): CSSProperties => ({ animationDelay: `${ms}ms` });

/**
 * A <details> that opens and closes smoothly: the body's height and opacity
 * are animated with the Web Animations API, and the element stays a real
 * <details> (keyboard, screen readers, find-in-page). Without element.animate
 * or with reduced motion it simply toggles.
 */
function Disclosure({ summary, children }: { summary: ReactNode; children: ReactNode }) {
  const details = useRef<HTMLDetailsElement>(null);
  const body = useRef<HTMLDivElement>(null);
  const running = useRef<Animation | null>(null);

  function toggle(e: MouseEvent) {
    const d = details.current;
    const b = body.current;
    if (!d || !b || typeof b.animate !== 'function' || prefersReducedMotion()) {
      if (d) d.dataset.state = d.open ? 'closed' : 'open';
      return; // the native toggle does the rest
    }
    e.preventDefault();
    const opening = d.dataset.state !== 'open';
    const from = d.open ? b.getBoundingClientRect().height : 0;
    running.current?.cancel();
    d.dataset.state = opening ? 'open' : 'closed';
    d.open = true;
    const to = opening ? b.scrollHeight : 0;
    const anim = b.animate(
      [
        { height: `${from}px`, opacity: opening ? 0 : 1 },
        { height: `${to}px`, opacity: opening ? 1 : 0 },
      ],
      { duration: 260, easing: 'cubic-bezier(0.2, 0.7, 0.2, 1)' },
    );
    running.current = anim;
    anim.onfinish = () => {
      running.current = null;
      if (!opening) d.open = false;
    };
  }

  return (
    <details ref={details} className={styles.details} data-state="closed">
      <summary onClick={toggle}>
        {summary}
        <svg className={styles.chevron} viewBox="0 0 24 24" aria-hidden="true" focusable="false">
          <path d="M6 9l6 6 6-6" />
        </svg>
      </summary>
      <div ref={body} className={styles.detailsBody}>
        {children}
      </div>
    </details>
  );
}

interface Props {
  result: Result;
  sessionId: string | null;
  client: ApiClient;
  onRestart: () => void;
}

export function ResultScreen({ result, sessionId, client, onRestart }: Props) {
  const [downloading, setDownloading] = useState(false);
  const [downloadFailed, setDownloadFailed] = useState(false);
  const progress = useCountUp(COUNT_MS);
  const settled = progress === 1;

  // The client fetches the JSON; a Blob URL and a temporary link save it as a file.
  async function downloadFhir() {
    if (!sessionId || downloading) return;
    setDownloading(true);
    setDownloadFailed(false);
    try {
      const text = await client.getFhirResponse(sessionId);
      const url = URL.createObjectURL(new Blob([text], { type: 'application/fhir+json' }));
      const link = document.createElement('a');
      link.href = url;
      link.download = 'recovery-quiz-response.json';
      document.body.appendChild(link);
      link.click();
      link.remove();
      URL.revokeObjectURL(url);
    } catch {
      setDownloadFailed(true);
    } finally {
      setDownloading(false);
    }
  }

  return (
    <section className={`${screen.screen} ${styles.result}`} aria-labelledby="result-title">
      <h1 id="result-title" className={`${screen.title} ${styles.enter}`}>Your recovery score</h1>

      <div className={styles.top}>
        <div className={`${styles.summary} ${styles.enter}`} style={delay(80)}>
          <ScoreRing score={result.overall} band={result.band} shown={result.overall * progress} settled={settled} />
          <p className={`${styles.band} ${styles.bandIn}`} style={delay(COUNT_MS + 80)}>{result.band}</p>
        </div>

        <div className={`${styles.domains} ${styles.enter}`} style={delay(160)}>
          <h2 className={styles.h2}>By area</h2>
          <ul className={styles.list}>
            {result.domains.map((d) => {
              const labelId = `domain-${d.domain}`;
              return (
                <li key={d.domain} className={styles.domain}>
                  <span id={labelId} className={styles.domainName}>{domainLabel(d.domain)}</span>
                  <meter className={styles.meter} min={0} max={100} value={settled ? d.score : d.score * progress} aria-labelledby={labelId} />
                  <span className={styles.domainScore}>{d.score}</span>
                </li>
              );
            })}
          </ul>
        </div>
      </div>

      {result.suggestions.length > 0 && (
        <div className={styles.suggestions}>
          <h2 className={`${styles.h2} ${styles.enter}`} style={delay(300)}>Suggestions</h2>
          <ul className={styles.list}>
            {result.suggestions.map((s, i) => (
              <li key={s.ruleId} className={`${styles.suggestion} ${styles.enter}`} style={delay(380 + i * 90)}>
                <p className={styles.suggestionText}>{s.text}</p>
                <Disclosure summary={<span>Because you answered</span>}>
                  <ul className={styles.triggers}>
                    {s.triggeredBy.map((t) => (
                      <li key={t.linkId}>{t.questionText} {'\u2014'} {t.answerDisplay}</li>
                    ))}
                  </ul>
                  {s.evidence.length > 0 && <p className={styles.evidence}>Evidence: {s.evidence.join(', ')}</p>}
                </Disclosure>
              </li>
            ))}
          </ul>
        </div>
      )}

      <div className={`${screen.disclaimer} ${styles.enter}`} style={delay(700)}>
        {DISCLAIMER.map((p) => <p key={p}>{p}</p>)}
      </div>

      <div className={`${btn.row} ${styles.enter}`} style={delay(760)}>
        <button type="button" className={btn.primary} onClick={onRestart}>Start again</button>
      </div>

      <div className={styles.fhir}>
        <button type="button" className={styles.fhirLink} disabled={downloading} onClick={() => void downloadFhir()}>
          View as FHIR record
        </button>
        {downloadFailed && <p role="status" className={styles.fhirError}>The record could not be downloaded. Please try again.</p>}
      </div>
      <p className={screen.how}><a href="/rundown">How this was built</a></p>
    </section>
  );
}
