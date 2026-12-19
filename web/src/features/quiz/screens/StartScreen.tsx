import { DISCLAIMER } from '../labels';
import btn from '../../../shared/ui/buttons.module.css';
import styles from './screen.module.css';

export function StartScreen({ pending, onStart }: { pending: boolean; onStart: () => void }) {
  return (
    <section className={styles.screen} aria-labelledby="start-title">
      <h1 id="start-title" className={styles.title}>Recovery Quiz</h1>
      <p className={styles.lead}>A short check of your sleep, training, wellbeing and stress.</p>
      <p className={styles.meta}>12 questions {'\u00b7'} about 2 minutes</p>
      <div className={styles.disclaimer}>
        {DISCLAIMER.map((p) => <p key={p}>{p}</p>)}
      </div>
      <div className={btn.row}>
        <button type="button" className={btn.primary} disabled={pending} onClick={onStart}>Start</button>
      </div>
      <p className={styles.how}><a href="/rundown">How this was built</a></p>
    </section>
  );
}
