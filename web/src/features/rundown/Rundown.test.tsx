import { render, screen, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { afterEach, describe, expect, it } from 'vitest';
import { App } from '../../app/App';
import { EDGES, NODES } from './diagram/archData';
import { concurrency, LAMBDA_CAP, SCENARIOS } from './sections/ScaleSection';
import Rundown from './Rundown';
import { DOMAINS, ITEMS, questionSets, sequences, sequencesPerDomain } from './data/questions';
import { worked } from './data/scoring';
import golden from '../../../../backend/content/testdata/golden/high_stress.json';

afterEach(() => window.history.pushState({}, '', '/'));

const section = (id: string) => {
  const el = document.getElementById(id);
  if (!el) throw new Error(`no section ${id}`);
  return within(el);
};

describe('the /rundown route', () => {
  it('lazy-loads and renders every section heading', async () => {
    window.history.pushState({}, '', '/rundown');
    render(<App />);
    expect(await screen.findByRole('heading', { level: 1, name: 'How Recovery Quiz is built' })).toBeInTheDocument();
    const h2 = screen.getAllByRole('heading', { level: 2 }).map((h) => h.textContent);
    expect(h2).toEqual([
      'The architecture, as deployed',
      'One answer, step by step',
      'The question flow',
      'Scoring, with a real example',
      'What happens when things go wrong',
      'Security and HIPAA',
      'From a push to the live site',
      'Scale and predictions',
      'The journey',
    ]);
    expect(screen.getByRole('link', { name: 'Take the quiz' })).toHaveAttribute('href', '/');
    expect(screen.getAllByRole('link', { name: /Back to the quiz/ })[0]).toHaveAttribute('href', '/');
    expect(screen.getByRole('link', { name: /GitHub repo/ })).toHaveAttribute('href', 'https://github.com/slavcho-m/recovery-quiz');
  });
});

describe('architecture map', () => {
  it('opens the panel for a node and closes it with Esc', async () => {
    const user = userEvent.setup();
    render(<Rundown />);
    const arch = section('architecture');
    expect(arch.getByRole('complementary', { name: 'Component details' })).toHaveTextContent('Select any box');

    await user.click(arch.getByRole('button', { name: 'CloudFront' }));
    const panel = arch.getByRole('complementary', { name: 'Component details' });
    expect(within(panel).getByRole('heading', { name: 'CloudFront' })).toBeInTheDocument();
    expect(within(panel).getByText('Why it was chosen')).toBeInTheDocument();
    expect(panel).toHaveTextContent('HSTS');
    expect(within(panel).getByRole('link', { name: /ADR: (one origin|CloudFront as the single origin)/ })).toHaveAttribute(
      'href',
      'https://github.com/slavcho-m/recovery-quiz/blob/main/docs/adr/cloudfront-single-domain-csp.md',
    );
    expect(arch.getByRole('button', { name: 'CloudFront' })).toHaveAttribute('aria-pressed', 'true');

    await user.keyboard('{Escape}');
    expect(arch.getByRole('complementary', { name: 'Component details' })).toHaveTextContent('Select any box');
  });

  it('opens a node by keyboard (Tab, Enter)', async () => {
    const user = userEvent.setup();
    render(<Rundown />);
    const arch = section('architecture');
    arch.getByRole('button', { name: 'Built now' });
    const node = arch.getByRole('button', { name: 'Browser' });
    node.focus();
    await user.keyboard('{Enter}');
    expect(within(arch.getByRole('complementary', { name: 'Component details' })).getByRole('heading', { name: 'Browser' })).toBeInTheDocument();
  });

  it('adds the dashed designed-for nodes with the toggle', async () => {
    const user = userEvent.setup();
    render(<Rundown />);
    const arch = section('architecture');
    expect(arch.queryByRole('button', { name: /Cognito/ })).toBeNull();
    await user.click(arch.getByRole('button', { name: 'Designed for' }));
    for (const label of ['WAF', 'Cognito + JWT', 'Weekly loop', 'Lab ingestion', 'EMR adapter']) {
      const b = arch.getByRole('button', { name: new RegExp(`^${label.replace('+', '\\+')}`) });
      expect(b).toHaveClass('designed');
    }
    await user.click(arch.getByRole('button', { name: 'Built now' }));
    expect(arch.queryByRole('button', { name: /Cognito/ })).toBeNull();
  });

  it('every edge connects two real nodes, and the text version lists them', async () => {
    const ids = new Set(NODES.map((n) => n.id));
    for (const e of EDGES) {
      expect(ids.has(e.from)).toBe(true);
      expect(ids.has(e.to)).toBe(true);
    }
    const user = userEvent.setup();
    render(<Rundown />);
    const arch = section('architecture');
    await user.click(arch.getByRole('button', { name: 'Show as text' }));
    const text = arch.getByRole('group', { name: /as text/ });
    expect(text).toHaveTextContent('Browser: The React 19 web app');
    expect(text).toHaveTextContent('\u2192 S3 web bucket: By default CloudFront serves the site');
    expect(arch.queryByRole('button', { name: 'CloudFront' })).toBeNull();
  });
});

describe('step-through', () => {
  it('moves forward and back and lights up the path', async () => {
    const user = userEvent.setup();
    render(<Rundown />);
    const s = section('one-answer');
    expect(s.getByText('Step 1 of 7')).toBeInTheDocument();
    expect(s.getByRole('button', { name: 'Back' })).toBeDisabled();
    expect(s.getByText('Browser')).toHaveClass('hot');
    expect(s.getByText('CloudFront')).not.toHaveClass('hot');

    await user.click(s.getByRole('button', { name: 'Next' }));
    expect(s.getByText('Step 2 of 7')).toBeInTheDocument();
    expect(s.getByRole('heading', { name: 'Through CloudFront' })).toBeInTheDocument();
    expect(s.getByText('CloudFront')).toHaveClass('hot');

    await user.click(s.getByRole('button', { name: 'Back' }));
    expect(s.getByText('Step 1 of 7')).toBeInTheDocument();
    for (let i = 0; i < 6; i++) await user.click(s.getByRole('button', { name: 'Next' }));
    expect(s.getByText('Step 7 of 7')).toBeInTheDocument();
    expect(s.getByRole('button', { name: 'Next' })).toBeDisabled();
  });

  it('explains the three side branches and has a text version', async () => {
    const user = userEvent.setup();
    render(<Rundown />);
    const s = section('one-answer');
    expect(s.getByRole('heading', { name: /Identical retry: a no-op 200/ })).toBeInTheDocument();
    expect(s.getByRole('heading', { name: /Stale version: 409/ })).toBeInTheDocument();
    expect(s.getByRole('heading', { name: 'Expired: 410' })).toBeInTheDocument();
    await user.click(s.getByRole('button', { name: 'Show as text' }));
    expect(s.getAllByRole('listitem').some((li) => li.textContent?.includes('Conditional write.'))).toBe(true);
  });
});

describe('question flow', () => {
  it('renders every question of the real questionnaire, area by area', async () => {
    const user = userEvent.setup();
    render(<Rundown />);
    const s = section('question-flow');
    let seen = 0;
    for (const d of DOMAINS) {
      await user.click(s.getByRole('button', { name: d.charAt(0).toUpperCase() + d.slice(1) }));
      for (const item of ITEMS.filter((i) => i.domain === d)) {
        expect(s.getByText(item.linkId, { selector: 'code' })).toBeInTheDocument();
        seen++;
      }
    }
    expect(seen).toBe(ITEMS.length);
    expect(ITEMS).toHaveLength(33);
  });

  it('derives 6 sequences per area and 1,296 question sets, and says so', () => {
    for (const d of DOMAINS) expect(sequences(d)).toHaveLength(6);
    expect(sequencesPerDomain()).toBe(6);
    expect(questionSets()).toBe(1296);
    render(<Rundown />);
    expect(section('question-flow').getByText(/1,296 question sets/)).toBeInTheDocument();
  });

  it('highlights the path an answer leads to', async () => {
    const user = userEvent.setup();
    render(<Rundown />);
    const s = section('question-flow');
    const card = (linkId: string) => {
      const li = s.getByText(linkId, { selector: 'code' }).closest('li');
      if (!li) throw new Error(linkId);
      return li;
    };
    expect(card('sleep_onset')).not.toHaveClass('qcardHot');

    await user.click(within(card('sleep_duration')).getByRole('button', { name: 'Under 6 hours' }));
    expect(card('sleep_onset')).toHaveClass('qcardHot');
    expect(card('sleep_late_bedtime')).not.toHaveClass('qcardHot');

    await user.click(within(card('sleep_onset')).getByRole('button', { name: 'Often' }));
    expect(card('sleep_caffeine')).toHaveClass('qcardHot');
    expect(card('sleep_alcohol')).not.toHaveClass('qcardHot');
  });

  it('has a text version of the tree', async () => {
    const user = userEvent.setup();
    render(<Rundown />);
    const s = section('question-flow');
    await user.click(s.getByRole('button', { name: 'Show as text' }));
    const text = s.getByRole('group', { name: /question flow, as text/ });
    expect(text).toHaveTextContent('On most nights, about how long do you sleep?');
    expect(text).toHaveTextContent('The 6 sequences');
  });
});

describe('scoring example', () => {
  it('reproduces the golden result exactly', () => {
    const w = worked();
    expect(w.overall).toBe(golden.result.overall);
    expect(w.band).toBe(golden.result.band);
    for (const r of w.rows) expect(r.shown).toBe(golden.result.domains.find((d) => d.domain === r.domain)?.score);
    render(<Rundown />);
    const s = section('scoring');
    expect(s.getByText(/175\/3/)).toBeInTheDocument();
    expect(s.getByText('Under-recovered', { selector: 'strong' })).toBeInTheDocument();
    expect(s.getAllByText(/Because you answered/)).toHaveLength(2);
  });
});

describe('other sections', () => {
  it('pipeline stages open "what it proves" and have a text version', async () => {
    const user = userEvent.setup();
    render(<Rundown />);
    const s = section('pipeline');
    await user.click(s.getByRole('button', { name: 'integration' }));
    expect(s.getByRole('region', { name: /selected stage/ })).toHaveTextContent('real DynamoDB engine');
    await user.click(s.getByRole('button', { name: 'Show as text' }));
    expect(s.getByRole('group', { name: /pipeline, as text/ })).toHaveTextContent('Live smoke test');
  });

  it('puts the spike scenario over the confirmed cap of 10', () => {
    const [review, , , spike] = SCENARIOS;
    expect(LAMBDA_CAP).toBe(10);
    expect(concurrency(spike!)).toBeGreaterThan(LAMBDA_CAP);
    expect(concurrency(spike!)).toBeCloseTo(11.67, 1);
    expect(concurrency(review!)).toBeCloseTo(0.02, 2);
    render(<Rundown />);
    const s = section('scale');
    expect(s.getByText(/ESTIMATE: about \$39 per million sessions/)).toBeInTheDocument();
    expect(s.getByText(/would throttle/)).toBeInTheDocument();
  });

  it('shows the implemented-now / for-real-PHI split and the journey phases', () => {
    render(<Rundown />);
    expect(section('security').getAllByRole('heading', { name: 'Implemented now' })).toHaveLength(4);
    expect(section('security').getAllByRole('heading', { name: 'For real PHI' })).toHaveLength(4);
    expect(section('journey').getByText('How it was built')).toBeInTheDocument();
    expect(section('resilience').getByText('Two writers (two tabs)')).toBeInTheDocument();
  });
});
