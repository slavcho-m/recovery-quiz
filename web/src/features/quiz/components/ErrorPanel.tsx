import type { QuizError } from '../useQuiz';
import btn from '../../../shared/ui/buttons.module.css';
import styles from './ErrorPanel.module.css';

const COPY: Record<QuizError, string> = {
  offline: "Can't reach the server. Check your connection.",
  server: 'Something went wrong on our side.',
  invalid: "That answer couldn't be saved, so we reloaded your quiz. Please try again.",
};

export function ErrorPanel({ error, pending, onRetry }: { error: QuizError; pending: boolean; onRetry: () => void }) {
  return (
    <div className={styles.panel} role="alert">
      <p>{COPY[error]}</p>
      {error !== 'invalid' && (
        <button type="button" className={btn.secondary} disabled={pending} onClick={onRetry}>Retry</button>
      )}
    </div>
  );
}
