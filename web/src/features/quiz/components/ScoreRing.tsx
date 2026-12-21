import styles from '../screens/ResultScreen.module.css';

const SIZE = 160;
const STROKE = 14;
const RADIUS = (SIZE - STROKE) / 2;
const CIRCUMFERENCE = 2 * Math.PI * RADIUS;

/** The band a score falls in, for the finishing flourish. Same edges as scoring.v1.json. */
export function scoreTier(score: number): 'high' | 'mid' | 'low' | 'rest' {
  if (score >= 80) return 'high';
  if (score >= 60) return 'mid';
  if (score >= 40) return 'low';
  return 'rest';
}

interface Props {
  score: number;
  band: string;
  /** The number to draw while counting up; the accessible name always carries the real score. */
  shown?: number;
  /** Set once the count-up has finished: plays the flourish for the score's band. */
  settled?: boolean;
}

/** The overall score as a ring. A score is not a grade: always the accent, a little lighter when lower, never red. */
export function ScoreRing({ score, band, shown, settled = false }: Props) {
  const clamped = Math.max(0, Math.min(100, score));
  const drawn = Math.max(0, Math.min(100, shown ?? clamped));
  const filled = (drawn / 100) * CIRCUMFERENCE;
  return (
    <svg
      className={`${styles.ring} ${settled ? styles.settled : ''}`}
      data-tier={scoreTier(clamped)}
      viewBox={`0 0 ${SIZE} ${SIZE}`}
      width={SIZE}
      height={SIZE}
      role="img"
      aria-label={`Recovery score ${clamped} out of 100, ${band}`}
    >
      <circle className={styles.ripple} cx={SIZE / 2} cy={SIZE / 2} r={RADIUS} fill="none" stroke="var(--accent)" strokeWidth={4} />
      <circle cx={SIZE / 2} cy={SIZE / 2} r={RADIUS} fill="none" stroke="var(--soft)" strokeWidth={STROKE} />
      <circle
        cx={SIZE / 2}
        cy={SIZE / 2}
        r={RADIUS}
        fill="none"
        stroke="var(--accent)"
        strokeOpacity={0.55 + 0.45 * (drawn / 100)}
        strokeWidth={STROKE}
        strokeLinecap="round"
        strokeDasharray={`${filled} ${CIRCUMFERENCE}`}
        transform={`rotate(-90 ${SIZE / 2} ${SIZE / 2})`}
      />
      <text
        x="50%"
        y="50%"
        textAnchor="middle"
        dominantBaseline="central"
        fill="var(--text)"
        fontSize="44"
        fontWeight="700"
        style={{ fontVariantNumeric: 'tabular-nums' }}
      >
        {Math.round(drawn)}
      </text>
    </svg>
  );
}
