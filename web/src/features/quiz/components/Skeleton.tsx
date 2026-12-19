import styles from './Skeleton.module.css';

/** A calm outline of a question while the first state loads. No spinner. */
export function Skeleton() {
  return (
    <div className={styles.skeleton} aria-busy="true" aria-label="Loading your quiz" role="status">
      <i className={styles.line} />
      <i className={styles.heading} />
      <i className={styles.row} />
      <i className={styles.row} />
      <i className={styles.row} />
    </div>
  );
}
