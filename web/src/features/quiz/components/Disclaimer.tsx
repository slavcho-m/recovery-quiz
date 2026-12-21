import { useId, useState } from 'react';
import { DISCLAIMER } from '../labels';
import styles from './Disclaimer.module.css';

/** The disclaimer box used on the start and result screens: one sentence, the full text on request. */
export function Disclaimer({ className = '' }: { className?: string }) {
  const [open, setOpen] = useState(false);
  const id = useId();
  return (
    <aside className={`${styles.note} ${className}`} aria-labelledby={`${id}-title`}>
      <h2 id={`${id}-title`} className={styles.title}>Disclaimer</h2>
      <p className={styles.line}>This quiz is for self-reflection only and is not medical advice.</p>
      <div id={`${id}-full`} className={styles.full} hidden={!open}>
        {DISCLAIMER.map((p) => <p key={p}>{p}</p>)}
      </div>
      <button
        type="button"
        className={styles.toggle}
        aria-expanded={open}
        aria-controls={`${id}-full`}
        onClick={() => setOpen((o) => !o)}
      >
        {open ? 'Show less' : 'Read the full disclaimer'}
      </button>
    </aside>
  );
}
