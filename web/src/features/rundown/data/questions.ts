// The question flow, derived from the real questionnaire (the same file the
// Go service embeds and the validator proves). Nothing here is hand-typed.
import questionnaireJson from '../../../../../backend/content/questionnaire.v1.json';

export interface Option {
  code: string;
  display: string;
  ordinalValue: number;
}

export interface Item {
  linkId: string;
  text: string;
  domain: string;
  role: 'base' | 'followUp';
  answerOption: Option[];
  enableWhen?: { question: string; operator: string; answerCode: string }[];
}

interface Questionnaire {
  version: string;
  domains: string[];
  followUps: { perDomain: number };
  pathBounds: { min: number; max: number };
  item: Item[];
}

export const questionnaire = questionnaireJson as unknown as Questionnaire;
export const ITEMS = questionnaire.item;
export const DOMAINS = questionnaire.domains;

const byId = new Map(ITEMS.map((i) => [i.linkId, i]));

/** 0 for an opener, 1 for the first follow-up, 2 for the second. */
export function depth(item: Item): 0 | 1 | 2 {
  if (item.role === 'base') return 0;
  const parent = byId.get(item.enableWhen?.[0]?.question ?? '');
  return parent && parent.role === 'base' ? 1 : 2;
}

/** The questions an answer switches on. */
export function leadsTo(parentId: string, code: string): Item[] {
  return ITEMS.filter((i) => i.enableWhen?.some((w) => w.question === parentId && w.answerCode === code));
}

/** For one question: which answers of which earlier question lead to it (the "answer groups"). */
export function reachedFrom(item: Item): { parent: Item; options: Option[] }[] {
  const out = new Map<string, Option[]>();
  for (const w of item.enableWhen ?? []) {
    const parent = byId.get(w.question);
    const option = parent?.answerOption.find((o) => o.code === w.answerCode);
    if (!parent || !option) continue;
    out.set(parent.linkId, [...(out.get(parent.linkId) ?? []), option]);
  }
  return [...out].flatMap(([id, options]) => {
    const parent = byId.get(id);
    return parent ? [{ parent, options }] : [];
  });
}

export interface DomainModel {
  domain: string;
  opener: Item;
  depth1: Item[];
  depth2: Item[];
}

export function domainModel(domain: string): DomainModel {
  const items = ITEMS.filter((i) => i.domain === domain);
  const opener = items.find((i) => i.role === 'base');
  if (!opener) throw new Error(`no opener for ${domain}`);
  return {
    domain,
    opener,
    depth1: items.filter((i) => depth(i) === 1),
    depth2: items.filter((i) => depth(i) === 2),
  };
}

/** Every distinct pair (first follow-up, second follow-up) a domain can ask. */
export function sequences(domain: string): { d1: Item; d2: Item }[] {
  const m = domainModel(domain);
  const seen = new Map<string, { d1: Item; d2: Item }>();
  for (const a of m.opener.answerOption) {
    for (const d1 of leadsTo(m.opener.linkId, a.code)) {
      for (const b of d1.answerOption) {
        for (const d2 of leadsTo(d1.linkId, b.code)) seen.set(`${d1.linkId}>${d2.linkId}`, { d1, d2 });
      }
    }
  }
  return [...seen.values()];
}

export const sequencesPerDomain = () => sequences(DOMAINS[0] ?? '').length;
export const questionSets = () => DOMAINS.reduce((n, d) => n * sequences(d).length, 1);

export const domainName = (d: string) => d.charAt(0).toUpperCase() + d.slice(1);
export const humanId = (id: string) => id.replace(/_/g, ' ');
