import { ApiError } from '@rq/api-client';
import type { ApiClient, Result, State, Step } from '@rq/api-client';
import { QueryClient, QueryClientProvider } from '@tanstack/react-query';
import { render, screen, waitFor } from '@testing-library/react';
import userEvent from '@testing-library/user-event';
import { describe, expect, it, vi } from 'vitest';
import { App } from './App';

const ID = 'abcdefghijklmnopqrstuv';
const OPTS = [
  { code: 'a', display: 'Option A' },
  { code: 'b', display: 'Option B' },
];

function step(n: number, answer?: string, role: 'base' | 'followUp' = 'base'): Step {
  return {
    linkId: `q${n}`, domain: 'sleep', role, text: `Question text ${n}`, type: 'choice', options: OPTS,
    ...(answer ? { answer: { code: answer } } : {}),
  };
}

/** A state with `answers` answered steps and the next one current (or none when done). */
function state(version: number, answers: string[], opts: { done?: boolean } = {}): State {
  const steps = answers.map((a, i) => step(i + 1, a));
  if (!opts.done) steps.push(step(answers.length + 1));
  return {
    sessionId: ID, version, status: 'in_progress',
    questionnaire: { url: 'u', version: '1' },
    progress: { answered: answers.length, total: 12 },
    steps, current: opts.done ? null : `q${answers.length + 1}`,
  };
}

const result: Result = {
  questionnaireUrl: 'u', questionnaireVersion: '1', scoringVersion: '1', overall: 72, band: 'Mostly recovered',
  domains: [], suggestions: [], breakdown: [],
};

function fakeClient(over: Partial<ApiClient> = {}): ApiClient {
  return {
    startSession: vi.fn(async () => state(1, [])),
    getSession: vi.fn(async () => state(1, [])),
    answer: vi.fn(async () => state(2, ['a'])),
    complete: vi.fn(async () => result),
    getResult: vi.fn(async () => result),
    getFhirResponse: vi.fn(async () => '{}'),
    ...over,
  };
}

function setup(client: ApiClient) {
  const queryClient = new QueryClient({ defaultOptions: { mutations: { retry: false } } });
  render(
    <QueryClientProvider client={queryClient}>
      <App client={client} />
    </QueryClientProvider>,
  );
  return userEvent.setup();
}

describe('quiz flow', () => {
  it('starts, answers and advances', async () => {
    const client = fakeClient();
    const user = setup(client);
    expect(screen.getByText(/12 questions/)).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: 'Start' }));
    expect(await screen.findByText('Question 1 of 12')).toBeInTheDocument();
    expect(client.startSession).toHaveBeenCalledWith(expect.stringMatching(/^[A-Za-z0-9_-]{8,64}$/));
    expect(localStorage.getItem('rq.sessionId')).toBe(ID);
    expect(screen.getByText('Quick check \u00b7 Sleep')).toBeInTheDocument();

    await user.click(screen.getByLabelText('Option A'));
    expect(client.answer).toHaveBeenCalledWith(ID, 'q1', { code: 'a' }, 1);
    expect(await screen.findByText('Question 2 of 12')).toBeInTheDocument();
    expect(screen.getByRole('progressbar')).toHaveAttribute('aria-valuenow', '2');
  });

  it('moves focus to the new question legend', async () => {
    const user = setup(fakeClient());
    await user.click(screen.getByRole('button', { name: 'Start' }));
    await screen.findByText('Question text 1');
    await user.click(screen.getByLabelText('Option A'));
    await waitFor(() => expect(screen.getByText('Question text 2')).toHaveFocus());
  });

  it('renders options as radios inside a fieldset with the question as legend', async () => {
    const user = setup(fakeClient());
    await user.click(screen.getByRole('button', { name: 'Start' }));
    const radios = await screen.findAllByRole('radio');
    expect(radios).toHaveLength(2);
    for (const r of radios) expect(r.closest('fieldset')).not.toBeNull();
    expect(screen.getByRole('group', { name: 'Question text 1' })).toBeInTheDocument();
  });

  it('keyboard: arrows only select, Next confirms', async () => {
    const client = fakeClient();
    const user = setup(client);
    await user.click(screen.getByRole('button', { name: 'Start' }));
    await screen.findByText('Question text 1');
    screen.getByLabelText('Option A').focus();
    await user.keyboard('{ArrowDown}');
    expect(screen.getByLabelText('Option B')).toBeChecked();
    expect(client.answer).not.toHaveBeenCalled();
    await user.click(screen.getByRole('button', { name: 'Next' }));
    expect(client.answer).toHaveBeenCalledWith(ID, 'q1', { code: 'b' }, 1);
  });

  it('Back shows the earlier answer; editing it renders the re-planned path', async () => {
    localStorage.setItem('rq.sessionId', ID);
    const replanned: State = {
      ...state(5, ['a', 'b']),
      steps: [step(1, 'a'), step(2, 'a'), { ...step(9, undefined, 'followUp'), text: 'New path question' }],
      current: 'q9',
    };
    const client = fakeClient({
      getSession: vi.fn(async () => state(4, ['a', 'b'])),
      answer: vi.fn(async () => replanned),
    });
    const user = setup(client);
    await user.click(await screen.findByRole('button', { name: 'Continue' }));
    expect(await screen.findByText('Question text 3')).toBeInTheDocument();

    await user.click(screen.getByRole('button', { name: 'Back' }));
    expect(await screen.findByText('Question text 2')).toBeInTheDocument();
    expect(screen.getByLabelText('Option B')).toBeChecked();

    await user.click(screen.getByLabelText('Option A'));
    expect(client.answer).toHaveBeenCalledWith(ID, 'q2', { code: 'a' }, 4);
    expect(await screen.findByText('New path question')).toBeInTheDocument();
    expect(screen.getByText('Question 3 of 12')).toBeInTheDocument();
    expect(screen.getByText('Sleep \u00b7 a bit more detail')).toBeInTheDocument();
  });

  it('a double tap sends one request', async () => {
    let release: (s: State) => void = () => {};
    const answer = vi.fn(() => new Promise<State>((r) => { release = r; }));
    const user = setup(fakeClient({ answer }));
    await user.click(screen.getByRole('button', { name: 'Start' }));
    const option = await screen.findByLabelText('Option A');
    await user.dblClick(option);
    expect(answer).toHaveBeenCalledTimes(1);
    release(state(2, ['a']));
    expect(await screen.findByText('Question 2 of 12')).toBeInTheDocument();
  });

  it('a 409 silently adopts the returned state', async () => {
    const conflict = new ApiError(409, 'version_conflict', 'moved on', state(6, ['a', 'a', 'b']));
    const user = setup(fakeClient({ answer: vi.fn(async () => { throw conflict; }) }));
    await user.click(screen.getByRole('button', { name: 'Start' }));
    await user.click(await screen.findByLabelText('Option A'));
    expect(await screen.findByText('Question 4 of 12')).toBeInTheDocument();
    expect(screen.queryByRole('alert')).not.toBeInTheDocument();
  });

  it('a 410 shows the expiry screen and clears storage', async () => {
    localStorage.setItem('rq.sessionId', ID);
    const getSession = vi.fn(async () => { throw new ApiError(410, 'session_expired', 'gone'); });
    const user = setup(fakeClient({ getSession }));
    expect(await screen.findByText('This session has expired.')).toBeInTheDocument();
    expect(screen.getByText('Your answers were deleted after 30 days.')).toBeInTheDocument();
    expect(localStorage.getItem('rq.sessionId')).toBeNull();
    await user.click(screen.getByRole('button', { name: 'Start again' }));
    expect(screen.getByRole('button', { name: 'Start' })).toBeInTheDocument();
  });

  it('offline keeps the selection and Retry recovers', async () => {
    const answer = vi
      .fn()
      .mockRejectedValueOnce(new ApiError(0, 'network', 'down'))
      .mockResolvedValueOnce(state(2, ['b']));
    const user = setup(fakeClient({ answer }));
    await user.click(screen.getByRole('button', { name: 'Start' }));
    await user.click(await screen.findByLabelText('Option B'));
    expect(await screen.findByText("Can't reach the server. Check your connection.")).toBeInTheDocument();
    expect(screen.getByLabelText('Option B')).toBeChecked();

    await user.click(screen.getByRole('button', { name: 'Retry' }));
    expect(await screen.findByText('Question 2 of 12')).toBeInTheDocument();
    expect(answer).toHaveBeenCalledTimes(2);
  });

  it('a stored session shows Resume, and Start over goes back to Start', async () => {
    localStorage.setItem('rq.sessionId', ID);
    const user = setup(fakeClient({ getSession: vi.fn(async () => state(3, ['a', 'b'])) }));
    expect(await screen.findByText('Pick up where you left off?')).toBeInTheDocument();
    await user.click(screen.getByRole('button', { name: 'Start over' }));
    expect(screen.getByRole('button', { name: 'Start' })).toBeInTheDocument();
    expect(localStorage.getItem('rq.sessionId')).toBeNull();
  });

  it('completes when every question is answered and shows the result', async () => {
    const client = fakeClient({ answer: vi.fn(async () => state(9, ['a', 'a', 'a'], { done: true })) });
    const user = setup(client);
    await user.click(screen.getByRole('button', { name: 'Start' }));
    await user.click(await screen.findByLabelText('Option A'));
    expect(await screen.findByRole('heading', { name: 'Your recovery score' })).toBeInTheDocument();
    expect(client.complete).toHaveBeenCalledWith(ID, 9);
    expect(screen.getByRole('img', { name: 'Recovery score 72 out of 100, Mostly recovered' })).toBeInTheDocument();
  });

  it('Start again on the result clears the stored session and returns to the start', async () => {
    const client = fakeClient({ answer: vi.fn(async () => state(9, ['a', 'a', 'a'], { done: true })) });
    const user = setup(client);
    await user.click(screen.getByRole('button', { name: 'Start' }));
    await user.click(await screen.findByLabelText('Option A'));
    await screen.findByRole('heading', { name: 'Your recovery score' });
    expect(localStorage.getItem('rq.sessionId')).toBe(ID);
    await user.click(screen.getByRole('button', { name: 'Start again' }));
    expect(localStorage.getItem('rq.sessionId')).toBeNull();
    expect(screen.getByRole('button', { name: 'Start' })).toBeInTheDocument();
  });
});
