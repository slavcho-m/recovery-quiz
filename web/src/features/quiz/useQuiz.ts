import { ApiError, createClient } from '@rq/api-client';
import type { ApiClient, Result, State, Step } from '@rq/api-client';
import { useMutation } from '@tanstack/react-query';
import { useCallback, useEffect, useRef, useState } from 'react';
import { sessionStore } from './sessionStore';

// Same origin in production (CloudFront routes /v1) and through the Vite proxy
// in development, so the base URL is empty.
export const defaultClient: ApiClient = createClient({ baseUrl: '' });

const NO_STEPS: Step[] = [];

export type Phase = 'loading' | 'start' | 'resume' | 'quiz' | 'result' | 'expired';
export type QuizError = 'offline' | 'server' | 'invalid';

function newKey(): string {
  const c = globalThis.crypto;
  if (c && typeof c.randomUUID === 'function') return c.randomUUID();
  return 'k' + Math.random().toString(36).slice(2) + Date.now().toString(36);
}

/**
 * The quiz as the server tells it. The hook never decides the next question
 * and never computes a score: it holds the session ID, the latest State the
 * server returned, and which step of that State is on screen.
 */
export function useQuiz(client: ApiClient = defaultClient) {
  const [phase, setPhase] = useState<Phase>(() => (sessionStore.get() ? 'loading' : 'start'));
  const [state, setState] = useState<State | null>(null);
  const [viewId, setViewId] = useState<string | null>(null); // null = the current question
  const [result, setResult] = useState<Result | null>(null);
  const [error, setError] = useState<QuizError | null>(null);
  const [notFound, setNotFound] = useState(false);

  const busy = useRef(false); // synchronous double-tap guard; isPending is a render behind
  const lastOp = useRef<(() => Promise<void>) | null>(null);
  const startKey = useRef<string | null>(null); // one Idempotency-Key per Start intent
  const stateRef = useRef<State | null>(null);

  const { mutateAsync, isPending } = useMutation({ mutationFn: (op: () => Promise<void>) => op() });

  const adopt = useCallback((s: State) => {
    stateRef.current = s;
    setState(s);
  }, []);

  // Settle on a State: show the right question, or finish when every question is answered.
  const settle = useCallback(
    async (s: State): Promise<void> => {
      if (s.status !== 'completed' && s.current === null) {
        // Every question is answered. Keep the last question on screen while the quiz is
        // completed: adopting this state first (current = null) would resolve the view to the
        // first question for the length of the round trip, which showed as a flash.
        stateRef.current = s;
        const r = await client.complete(s.sessionId, s.version);
        adopt(s);
        setResult(r);
        setPhase('result');
        return;
      }
      adopt(s);
      if (s.status === 'completed') {
        setResult(await client.getResult(s.sessionId));
        setPhase('result');
      } else {
        setPhase('quiz');
      }
    },
    [adopt, client],
  );

  const fail = useCallback(
    async (err: unknown): Promise<void> => {
      if (err instanceof ApiError) {
        if (err.status === 409 && err.code === 'version_conflict' && err.state) {
          // Another tab moved the session on: quietly show where it really is.
          setViewId(null);
          await settle(err.state);
          return;
        }
        if (err.status === 410 || err.status === 404) {
          sessionStore.clear();
          setNotFound(err.status === 404);
          setPhase('expired');
          return;
        }
        if (err.status === 422) {
          setError('invalid');
          const id = stateRef.current?.sessionId;
          if (id) {
            try {
              adopt(await client.getSession(id));
            } catch {
              /* the message is already shown */
            }
          }
          return;
        }
        setError(err.status === 0 ? 'offline' : 'server');
        return;
      }
      setError('server');
    },
    [adopt, client, settle],
  );

  const run = useCallback(
    async (op: () => Promise<void>): Promise<void> => {
      if (busy.current) return;
      busy.current = true;
      lastOp.current = op;
      setError(null);
      try {
        await mutateAsync(async () => {
          try {
            await op();
          } catch (err) {
            try {
              await fail(err);
            } catch (again) {
              setError(again instanceof ApiError && again.status !== 0 ? 'server' : 'offline');
            }
          }
        });
      } finally {
        busy.current = false;
      }
    },
    [fail, mutateAsync],
  );

  // Refresh: ask the server where this session is.
  const booted = useRef(false);
  useEffect(() => {
    if (booted.current) return;
    booted.current = true;
    const id = sessionStore.get();
    if (!id) return;
    void run(async () => {
      const s = await client.getSession(id);
      adopt(s);
      if (s.status === 'completed') await settle(s);
      else setPhase('resume');
    });
  }, [adopt, client, run, settle]);

  const start = useCallback(
    () =>
      run(async () => {
        startKey.current ??= newKey();
        const s = await client.startSession(startKey.current);
        startKey.current = null;
        sessionStore.set(s.sessionId);
        setViewId(null);
        setResult(null);
        await settle(s);
      }),
    [client, run, settle],
  );

  const continueSession = useCallback(
    () => run(async () => settle(stateRef.current as State)),
    [run, settle],
  );

  const restart = useCallback(() => {
    sessionStore.clear();
    stateRef.current = null;
    setState(null);
    setResult(null);
    setViewId(null);
    setError(null);
    setNotFound(false);
    setPhase('start');
  }, []);

  const steps = state?.steps ?? NO_STEPS;
  const viewedId = viewId ?? state?.current ?? null;
  const index = Math.max(0, steps.findIndex((s) => s.linkId === viewedId));
  const step: Step | null = steps[index] ?? null;

  // Tap or Next on a question: save it, then move to the step after it.
  const choose = useCallback(
    (linkId: string, code: string) =>
      run(async () => {
        const s = stateRef.current as State;
        const next = await client.answer(s.sessionId, linkId, { code }, s.version);
        const after = next.steps[next.steps.findIndex((x) => x.linkId === linkId) + 1];
        setViewId(after && after.linkId !== next.current ? after.linkId : null);
        await settle(next);
      }),
    [client, run, settle],
  );

  const forward = useCallback(() => {
    const after = steps[index + 1];
    if (after) setViewId(after.linkId === state?.current ? null : after.linkId);
  }, [index, state, steps]);

  const back = useCallback(() => {
    const before = steps[index - 1];
    if (before) setViewId(before.linkId);
  }, [index, steps]);

  const retry = useCallback(() => {
    const op = lastOp.current;
    if (op) void run(op);
  }, [run]);

  return {
    phase, state, step, index, result, error, notFound,
    pending: isPending,
    start, continueSession, restart, choose, forward, back, retry,
  };
}
