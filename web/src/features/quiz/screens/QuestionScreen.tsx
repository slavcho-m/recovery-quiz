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
  if (shownId !== step.linkId) {
    // A different question is on screen: start from its saved answer.
    setShownId(step.linkId);
    setChoice(step.answer?.code ?? null);
  }
  const legend = useRef<HTMLLegendElement>(null);

  // A new question: screen-reader users hear it straight away.
  useEffect(() => {
    legend.current?.focus();
  }, [step.linkId]);

  const confirm = (code: string) => {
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
          <button type="button" className={btn.text} disabled={pending} onClick={onBack}>Back</button>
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
      <div key={step.linkId} className={styles.enter}>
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
        <button type="button" className={btn.primary} disabled={pending || choice === null} onClick={() => choice && confirm(choice)}>
          Next
        </button>
      </div>
    </section>
  );
}
