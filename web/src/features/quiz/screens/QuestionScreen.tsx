import type { Step } from '@rq/api-client';
import { useEffect, useRef, useState } from 'react';
import type { MouseEvent } from 'react';
import { areaLabel } from '../labels';
import type { QuizError } from '../useQuiz';
import btn from '../../../shared/ui/buttons.module.css';
import { ErrorPanel } from '../components/ErrorPanel';
import styles from './QuestionScreen.module.css';

interface Props {
  step: Step;
  number: number; // 1-based position on screen
  total: number;
  pending: boolean;
  error: QuizError | null;
  onChoose: (linkId: string, code: string) => void;
  onForward: () => void; // unchanged answer: just move on, nothing to save
  onBack: () => void;
  onRetry: () => void;
}

export function QuestionScreen({ step, number, total, pending, error, onChoose, onForward, onBack, onRetry }: Props) {
  // The selection is kept here, so a failed save leaves it in place for Retry.
  const [choice, setChoice] = useState<string | null>(step.answer?.code ?? null);
  const [shownId, setShownId] = useState(step.linkId);
  // The server decides the next question, so a save is a round trip. The current question slides
  // out the moment an answer is confirmed, while the save runs; the next one slides in when the server
  // answers. A failed save brings the question back (replay re-runs its entrance).
  const [leaving, setLeaving] = useState(false);
  const [replay, setReplay] = useState(0);
  if (shownId !== step.linkId) {
    // A different question is on screen: start from its saved answer.
    setShownId(step.linkId);
    setChoice(step.answer?.code ?? null);
    setLeaving(false);
  }
  useEffect(() => {
    if (!pending && leaving) {
      setLeaving(false);
      setReplay((n) => n + 1);
    }
  }, [pending]); // eslint-disable-line react-hooks/exhaustive-deps -- only the end of a save matters

  // Only a save still running well after the slide-out shows a small spinner.
  const [slow, setSlow] = useState(false);
  useEffect(() => {
    if (!pending) {
      setSlow(false);
      return;
    }
    const timer = setTimeout(() => setSlow(true), 430);
    return () => clearTimeout(timer);
  }, [pending]);
  const legend = useRef<HTMLLegendElement>(null);

  // A new question: screen-reader users hear it straight away.
  useEffect(() => {
    legend.current?.focus();
  }, [step.linkId]);

  const confirm = (code: string) => {
    setLeaving(true);
    if (code === step.answer?.code) onForward();
    else onChoose(step.linkId, code);
  };

  // A pointer tap (detail > 0) selects, saves and advances. Arrow keys and
  // Space fire click with detail 0: they only select, and Next confirms.
  const onOptionClick = (e: MouseEvent, code: string) => {
    if (e.detail > 0 && !pending) confirm(code);
  };

  return (
    <section className={styles.screen}>
      <div className={styles.top}>
        {number > 1 ? (
          <button type="button" className={btn.text} onClick={() => !pending && onBack()}>Back</button>
        ) : (
          <span />
        )}
        <p className={styles.count} role="status" aria-live="polite">Question {number} of {total}</p>
      </div>
      <div
        className={styles.bar}
        role="progressbar"
        aria-label="Quiz progress"
        aria-valuemin={1}
        aria-valuemax={total}
        aria-valuenow={number}
        aria-valuetext={`Question ${number} of ${total}`}
      >
        <i style={{ width: `${(number / total) * 100}%` }} />
      </div>
      {pending && slow && <span className={styles.spinner} aria-hidden="true" />}
      <div key={`${step.linkId}-${replay}`} className={`${styles.enter} ${leaving ? styles.leave : ''}`}>
        <p className={styles.area}>{areaLabel(step)}</p>
        <fieldset className={styles.options} disabled={pending}>
          <legend ref={legend} tabIndex={-1} className={styles.question}>{step.text}</legend>
          {(step.options ?? []).map((o) => (
            <label key={o.code} className={styles.option} onClick={(e) => onOptionClick(e, o.code)}>
              <input
                type="radio"
                name={step.linkId}
                value={o.code}
                checked={choice === o.code}
                onChange={() => setChoice(o.code)}
              />
              <span>{o.display}</span>
            </label>
          ))}
        </fieldset>
      </div>
      {error && <ErrorPanel error={error} pending={pending} onRetry={onRetry} />}
      <div className={btn.row}>
        <button type="button" className={btn.primary} disabled={choice === null} onClick={() => !pending && choice && confirm(choice)}>
          Next
        </button>
      </div>
    </section>
  );
}
