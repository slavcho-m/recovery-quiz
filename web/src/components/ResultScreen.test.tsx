import type { ApiClient, Result } from '@rq/api-client';
import { render, screen, waitFor, within } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { DISCLAIMER } from '../labels';
import { ResultScreen } from './ResultScreen';

const result: Result = {
  questionnaireUrl: 'u',
  questionnaireVersion: '1',
  scoringVersion: '1',
  overall: 72,
  band: 'Mostly recovered',
  domains: [
    { domain: 'sleep', score: 80 },
    { domain: 'training', score: 65 },
    { domain: 'wellbeing', score: 70 },
    { domain: 'stress', score: 55 },
  ],
  suggestions: [
    {
      ruleId: 'r1', domain: 'sleep', text: 'Keep a regular bedtime.', evidence: ['E S12'],
      triggeredBy: [{ linkId: 'sleep_duration', questionText: 'How long do you sleep?', answerDisplay: 'Under 6 hours' }],
    },
    { ruleId: 'r2', domain: 'stress', text: 'Take a short walk.', evidence: [], triggeredBy: [{ linkId: 'stress_load', questionText: 'How stressed are you?', answerDisplay: 'Often' }] },
  ],
  breakdown: [],
};

const client = (over: Partial<ApiClient> = {}) => ({ getFhirResponse: vi.fn(async () => '{"resourceType":"QuestionnaireResponse"}'), ...over }) as unknown as ApiClient;

describe('result screen', () => {
  it('renders the ring, band, four domains, suggestions and disclaimer', () => {
    render(<ResultScreen result={result} sessionId="s" client={client()} onRestart={() => {}} />);
    expect(screen.getByRole('heading', { name: 'Your recovery score' })).toBeInTheDocument();
    const ring = screen.getByRole('img', { name: 'Recovery score 72 out of 100, Mostly recovered' });
    expect(within(ring).getByText('72')).toBeInTheDocument();
    expect(screen.getByText('Mostly recovered', { selector: 'p' })).toBeInTheDocument();
    for (const [name, value] of [['Sleep', 80], ['Training', 65], ['Wellbeing', 70], ['Stress', 55]] as const) {
      expect(screen.getByRole('meter', { name })).toHaveAttribute('value', String(value));
    }
    expect(screen.getByText('Keep a regular bedtime.')).toBeInTheDocument();
    expect(screen.getByText('Take a short walk.')).toBeInTheDocument();
    for (const p of DISCLAIMER) expect(screen.getByText(p)).toBeInTheDocument();
  });

  it('lists the answers behind a suggestion and keeps evidence inside the disclosure', async () => {
    const user = userEvent.setup();
    render(<ResultScreen result={result} sessionId="s" client={client()} onRestart={() => {}} />);
    const first = screen.getAllByText('Because you answered')[0] as HTMLElement;
    const details = first.closest('details') as HTMLDetailsElement;
    expect(details.open).toBe(false);
    await user.click(first);
    expect(details.open).toBe(true);
    expect(within(details).getByText('How long do you sleep? \u2014 Under 6 hours')).toBeInTheDocument();
    expect(within(details).getByText('Evidence: E S12')).toBeInTheDocument();
    expect(screen.getAllByText(/Evidence:/)).toHaveLength(1);
  });

  it('starts again on request', async () => {
    const onRestart = vi.fn();
    render(<ResultScreen result={result} sessionId="s" client={client()} onRestart={onRestart} />);
    await userEvent.setup().click(screen.getByRole('button', { name: 'Start again' }));
    expect(onRestart).toHaveBeenCalledOnce();
  });

  it('downloads the FHIR record through the client', async () => {
    const c = client();
    const create = vi.fn(() => 'blob:x');
    const revoke = vi.fn();
    Object.assign(URL, { createObjectURL: create, revokeObjectURL: revoke });
    const click = vi.spyOn(HTMLAnchorElement.prototype, 'click').mockImplementation(() => {});
    render(<ResultScreen result={result} sessionId="sess1" client={c} onRestart={() => {}} />);
    await userEvent.setup().click(screen.getByRole('button', { name: 'View as FHIR record' }));
    await waitFor(() => expect(click).toHaveBeenCalledOnce());
    expect(c.getFhirResponse).toHaveBeenCalledWith('sess1');
    expect(create).toHaveBeenCalledOnce();
    expect(revoke).toHaveBeenCalledWith('blob:x');
    click.mockRestore();
  });

  it('says so when the download fails', async () => {
    const c = client({ getFhirResponse: vi.fn(async () => { throw new Error('x'); }) });
    render(<ResultScreen result={result} sessionId="s" client={c} onRestart={() => {}} />);
    await userEvent.setup().click(screen.getByRole('button', { name: 'View as FHIR record' }));
    expect(await screen.findByRole('status')).toHaveTextContent('could not be downloaded');
  });
});
