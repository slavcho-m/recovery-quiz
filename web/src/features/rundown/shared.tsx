import type { ReactNode } from 'react';
import styles from './rundown.module.css';

interface SectionProps {
  id: string;
  number: number;
  title: string;
  summary: string;
  children: ReactNode;
}

/** One screen-ish block: a number, a heading and a one-line summary. */
export function Section({ id, number, title, summary, children }: SectionProps) {
  return (
    <section id={id} className={styles.section} aria-labelledby={`${id}-title`}>
      <header className={styles.sectionHead}>
        <p className={styles.sectionNo} aria-hidden="true">{String(number).padStart(2, '0')}</p>
        <h2 id={`${id}-title`} className={styles.h2}>{title}</h2>
        <p className={styles.summary}>{summary}</p>
      </header>
      {children}
    </section>
  );
}

/** The visible "Show as text" switch every diagram has. */
export function TextToggle({ on, onChange }: { on: boolean; onChange: (on: boolean) => void }) {
  return (
    <button type="button" className={styles.pill} aria-pressed={on} onClick={() => onChange(!on)}>
      {on ? 'Show as diagram' : 'Show as text'}
    </button>
  );
}

export function Caption({ children }: { children: ReactNode }) {
  return <p className={styles.caption}>{children}</p>;
}

export function Legend({ items }: { items: { swatch: string; text: string }[] }) {
  return (
    <ul className={styles.legend} aria-label="Legend">
      {items.map((i) => (
        <li key={i.text}>
          <span className={`${styles.swatch} ${styles[i.swatch]}`} aria-hidden="true" />
          {i.text}
        </li>
      ))}
    </ul>
  );
}

export const ExternalLink = ({ href, children }: { href: string; children: ReactNode }) => (
  <a href={href} target="_blank" rel="noreferrer noopener">{children}<span className={styles.srOnly}> (opens in a new tab)</span></a>
);
