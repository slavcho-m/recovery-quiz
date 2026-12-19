import btn from '../../../shared/ui/buttons.module.css';
import styles from './screen.module.css';

export function ExpiredScreen({ notFound, onRestart }: { notFound: boolean; onRestart: () => void }) {
  return (
    <section className={styles.screen} aria-labelledby="expired-title">
      <h1 id="expired-title" className={styles.title}>{notFound ? 'We couldn\u2019t find that session.' : 'This session has expired.'}</h1>
      <p className={styles.lead}>
        {notFound ? 'It may have been deleted. You can start a new one.' : 'Your answers were deleted after 30 days.'}
      </p>
      <div className={btn.row}>
        <button type="button" className={btn.primary} onClick={onRestart}>Start again</button>
      </div>
    </section>
  );
}
