import type { Step } from '@rq/api-client';

const DOMAIN: Record<string, string> = { sleep: 'Sleep', training: 'Training', wellbeing: 'Wellbeing', stress: 'Stress' };

export function domainLabel(domain: string): string {
  return DOMAIN[domain] ?? domain.charAt(0).toUpperCase() + domain.slice(1);
}

/** The openers are a quick check; the follow-ups dig into one area. This makes the branching visible. */
export function areaLabel(step: Step): string {
  const d = domainLabel(step.domain);
  return step.role === 'base' ? `Quick check \u00b7 ${d}` : `${d} \u00b7 a bit more detail`;
}

export const DISCLAIMER = [
  "This quiz is for general information and self-reflection only. It is not medical advice and does not diagnose, treat or prevent any condition. Your score and tips are based on your answers and on general habits, and they can't take your health, medicines or circumstances into account. If you have concerns about your sleep, stress, mood or health, talk to a qualified healthcare professional.",
  'We never ask for your name, email or any other identifying details. Your answers are stored anonymously and deleted automatically 30 days after your last activity.',
];
