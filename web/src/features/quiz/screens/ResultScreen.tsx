import type { ApiClient, Result } from '@rq/api-client';
import { useState } from 'react';
import { DISCLAIMER, domainLabel } from '../labels';
import btn from '../../../shared/ui/buttons.module.css';
import styles from './ResultScreen.module.css';
import screen from './screen.module.css';
import { ScoreRing } from '../components/ScoreRing';

interface Props {
  result: Result;
  sessionId: string | null;
  client: ApiClient;
  onRestart: () => void;
}

export function ResultScreen({ result, sessionId, client, onRestart }: Props) {
  const [downloading, setDownloading] = useState(false);
  const [downloadFailed, setDownloadFailed] = useState(false);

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
      <h1 id="result-title" className={screen.title}>Your recovery score</h1>

      <div className={styles.top}>
        <div className={styles.summary}>
          <ScoreRing score={result.overall} band={result.band} />
          <p className={styles.band}>{result.band}</p>
        </div>

        <div className={styles.domains}>
          <h2 className={styles.h2}>By area</h2>
          <ul className={styles.list}>
            {result.domains.map((d) => {
              const labelId = `domain-${d.domain}`;
              return (
                <li key={d.domain} className={styles.domain}>
                  <span id={labelId} className={styles.domainName}>{domainLabel(d.domain)}</span>
                  <meter className={styles.meter} min={0} max={100} value={d.score} aria-labelledby={labelId} />
                  <span className={styles.domainScore}>{d.score}</span>
                </li>
              );
            })}
          </ul>
        </div>
      </div>

      {result.suggestions.length > 0 && (
        <div className={styles.suggestions}>
          <h2 className={styles.h2}>Suggestions</h2>
          <ul className={styles.list}>
            {result.suggestions.map((s) => (
              <li key={s.ruleId} className={styles.suggestion}>
                <p className={styles.suggestionText}>{s.text}</p>
                <details className={styles.details}>
                  <summary>Because you answered</summary>
                  <ul className={styles.triggers}>
                    {s.triggeredBy.map((t) => (
                      <li key={t.linkId}>{t.questionText} {'\u2014'} {t.answerDisplay}</li>
                    ))}
                  </ul>
                  {s.evidence.length > 0 && <p className={styles.evidence}>Evidence: {s.evidence.join(', ')}</p>}
                </details>
              </li>
            ))}
          </ul>
        </div>
      )}

      <div className={screen.disclaimer}>
        {DISCLAIMER.map((p) => <p key={p}>{p}</p>)}
      </div>

      <div className={btn.row}>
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
