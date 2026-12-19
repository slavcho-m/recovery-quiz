// The worked example is computed here the way the Go service does it: integer
// points, exact fractions, one half-up rounding per displayed number. The test
// checks the answer against the golden file's own numbers.
import golden from '../../../../../backend/content/testdata/golden/high_stress.json';
import scoringJson from '../../../../../backend/content/scoring.v1.json';

export interface Frac {
  n: bigint;
  d: bigint;
}

const gcd = (a: bigint, b: bigint): bigint => (b === 0n ? a : gcd(b, a % b));

export function frac(n: bigint, d: bigint): Frac {
  const g = gcd(n < 0n ? -n : n, d) || 1n;
  return { n: n / g, d: d / g };
}
export const add = (a: Frac, b: Frac) => frac(a.n * b.d + b.n * a.d, a.d * b.d);
export const div = (a: Frac, k: bigint) => frac(a.n, a.d * k);
/** Round half up (all values here are non-negative). */
export const roundHalfUp = (f: Frac) => Number((2n * f.n + f.d) / (2n * f.d));
export const show = (f: Frac) => (f.d === 1n ? `${f.n}` : `${f.n}/${f.d}`);
/** A decimal for people, to two places. */
export const decimal = (f: Frac) => (Number(f.n * 10000n / f.d) / 10000).toFixed(2);

interface Band {
  min: number;
  label: string;
}
const weights = scoringJson.weights as Record<string, number>;
export const BANDS = scoringJson.bands as Band[];
export const bandFor = (overall: number) => [...BANDS].sort((a, b) => b.min - a.min).find((b) => overall >= b.min)?.label ?? '';

export interface DomainRow {
  domain: string;
  points: number;
  max: number;
  exact: Frac;
  shown: number;
}

export function worked() {
  const result = golden.result;
  const rows: DomainRow[] = result.domains.map((d) => {
    const parts = result.breakdown.filter((b) => b.domain === d.domain);
    const points = parts.reduce((s, b) => s + b.points, 0);
    const max = parts.reduce((s, b) => s + b.maxPoints, 0);
    const exact = frac(BigInt(100 * points), BigInt(max));
    return { domain: d.domain, points, max, exact, shown: roundHalfUp(exact) };
  });
  const weightSum = rows.reduce((s, r) => s + (weights[r.domain] ?? 0), 0);
  const sum = rows.reduce((acc, r) => add(acc, frac(r.exact.n * BigInt(weights[r.domain] ?? 0), r.exact.d)), frac(0n, 1n));
  const overallExact = div(sum, BigInt(weightSum));
  const overall = roundHalfUp(overallExact);
  return {
    rows,
    sum,
    weightSum,
    overallExact,
    overall,
    band: bandFor(overall),
    suggestions: result.suggestions,
    golden: result,
  };
}
