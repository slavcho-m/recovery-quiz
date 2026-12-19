import btn from '../../../shared/ui/buttons.module.css';
import styles from './screen.module.css';

export function ResumeScreen({ pending, onContinue, onStartOver }: { pending: boolean; onContinue: () => void; onStartOver: () => void }) {
  return (
    <section className={styles.screen} aria-labelledby="resume-title">
      <h1 id="resume-title" className={styles.title}>Pick up where you left off?</h1>
      <div className={btn.row}>
        <button type="button" className={btn.secondary} disabled={pending} onClick={onStartOver}>Start over</button>
        <button type="button" className={btn.primary} disabled={pending} onClick={onContinue}>Continue</button>
      </div>
    </section>
  );
}
