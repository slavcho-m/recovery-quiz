import type { Answer, Result, State } from './types';

/** A failed call. status 0 means it never got an HTTP answer (network error or timeout). */
export class ApiError extends Error {
  readonly status: number;
  readonly code: string;
  readonly detail: string;
  /** Only on version_conflict: the session as it is now. */
  readonly state?: State;

  constructor(status: number, code: string, detail: string, state?: State) {
    super(detail || code);
    this.name = 'ApiError';
    this.status = status;
    this.code = code;
    this.detail = detail;
    this.state = state;
  }
}

export interface ClientOptions {
  baseUrl: string;
  fetch?: typeof fetch;
  timeoutMs?: number;
  /** Waits before retry 1 and 2. Defaults to 300 and 900 ms (plus jitter). Mainly for tests. */
  retryDelaysMs?: number[];
}

export interface ApiClient {
  startSession(idempotencyKey: string): Promise<State>;
  getSession(id: string): Promise<State>;
  answer(id: string, linkId: string, answer: Answer, expectedVersion: number): Promise<State>;
  complete(id: string, expectedVersion: number): Promise<Result>;
  getResult(id: string): Promise<Result>;
  /** The completed session as a FHIR QuestionnaireResponse: the raw JSON text, ready to save as a file. */
  getFhirResponse(id: string): Promise<string>;
}

const RETRYABLE_STATUS = new Set([502, 503, 504]);

export function createClient(options: ClientOptions): ApiClient {
  const baseUrl = options.baseUrl.replace(/\/+$/, '');
  const doFetch = options.fetch ?? ((input, init) => fetch(input, init));
  const timeoutMs = options.timeoutMs ?? 10_000;
  const delays = options.retryDelaysMs ?? [300, 900];

  // One attempt. The timeout lives here, in the transport, so every call has
  // one: a hung server must never hang the UI.
  async function attempt(method: string, path: string, headers: Record<string, string>, body?: unknown): Promise<Response> {
    const controller = new AbortController();
    const timer = setTimeout(() => controller.abort(), timeoutMs);
    try {
      return await doFetch(baseUrl + path, {
        method,
        headers: body === undefined ? headers : { ...headers, 'Content-Type': 'application/json' },
        body: body === undefined ? undefined : JSON.stringify(body),
        signal: controller.signal,
      });
    } catch (err) {
      if (controller.signal.aborted) throw new ApiError(0, 'timeout', 'The server took too long to answer.');
      throw new ApiError(0, 'network', err instanceof Error ? err.message : 'Network error');
    } finally {
      clearTimeout(timer);
    }
  }

  async function toError(res: Response): Promise<ApiError> {
    let parsed: unknown;
    try {
      parsed = JSON.parse(await res.text());
    } catch {
      parsed = undefined;
    }
    const p = parsed as { code?: unknown; detail?: unknown; state?: State } | null | undefined;
    if (p && typeof p === 'object' && typeof p.code === 'string') {
      return new ApiError(res.status, p.code, typeof p.detail === 'string' ? p.detail : '', p.state);
    }
    return new ApiError(res.status, 'unexpected', res.statusText || `HTTP ${res.status}`);
  }

  // Retries only what is safe and useful: network errors, timeouts and
  // 502/503/504, at most twice. A 4xx is the server's decision; asking again
  // gets the same answer.
  async function request<T>(method: string, path: string, headers: Record<string, string> = {}, body?: unknown, raw = false): Promise<T> {
    for (let tries = 0; ; tries++) {
      let failure: ApiError;
      try {
        const res = await attempt(method, path, headers, body);
        if (res.ok) return (raw ? await res.text() : await res.json()) as T;
        failure = await toError(res);
      } catch (err) {
        if (!(err instanceof ApiError)) throw err;
        failure = err;
      }
      const retryable = failure.status === 0 || RETRYABLE_STATUS.has(failure.status);
      if (!retryable || tries >= delays.length) throw failure;
      const base = delays[tries] ?? 0;
      await new Promise((r) => setTimeout(r, base * (0.75 + Math.random() * 0.5)));
    }
  }

  const sid = (id: string) => `/v1/sessions/${encodeURIComponent(id)}`;

  return {
    startSession: (key) => request<State>('POST', '/v1/sessions', { 'Idempotency-Key': key }),
    getSession: (id) => request<State>('GET', sid(id)),
    answer: (id, linkId, answer, expectedVersion) =>
      request<State>('PUT', `${sid(id)}/answers/${encodeURIComponent(linkId)}`, {}, { answer, expectedVersion }),
    complete: (id, expectedVersion) => request<Result>('POST', `${sid(id)}/complete`, {}, { expectedVersion }),
    getResult: (id) => request<Result>('GET', `${sid(id)}/result`),
    getFhirResponse: (id) => request<string>('GET', `${sid(id)}/fhir`, {}, undefined, true),
  };
}
