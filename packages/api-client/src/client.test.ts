import { describe, expect, it, vi } from 'vitest';
import { ApiError, createClient } from './client';
import type { State } from './types';

const state = { sessionId: 'a'.repeat(22), version: 3, status: 'in_progress', current: 'x' } as unknown as State;
const json = (status: number, body: unknown, type = 'application/json') =>
  new Response(JSON.stringify(body), { status, headers: { 'Content-Type': type } });
const problem = (status: number, code: string, extra: object = {}) =>
  json(status, { type: 't', title: 't', status, detail: `d-${code}`, code, ...extra }, 'application/problem+json');

function make(fetchImpl: typeof fetch, timeoutMs = 50) {
  return createClient({ baseUrl: 'http://x/', fetch: fetchImpl, timeoutMs, retryDelaysMs: [1, 1] });
}

describe('api client', () => {
  it('sends the Idempotency-Key header and parses the state', async () => {
    const f = vi.fn(async () => json(201, state));
    const out = await make(f).startSession('key-12345678');
    expect(out.version).toBe(3);
    const [url, init] = f.mock.calls[0] as unknown as [string, RequestInit];
    expect(url).toBe('http://x/v1/sessions');
    expect((init.headers as Record<string, string>)['Idempotency-Key']).toBe('key-12345678');
  });

  it('sends answers as JSON with expectedVersion', async () => {
    const f = vi.fn(async () => json(200, state));
    await make(f).answer('s', 'q 1', { code: 'a' }, 4);
    const [url, init] = f.mock.calls[0] as unknown as [string, RequestInit];
    expect(url).toBe('http://x/v1/sessions/s/answers/q%201');
    expect(init.method).toBe('PUT');
    expect(JSON.parse(init.body as string)).toEqual({ answer: { code: 'a' }, expectedVersion: 4 });
  });

  it('times out a hung request in the transport, after the retries', async () => {
    const f = vi.fn((_: unknown, init?: RequestInit) =>
      new Promise<Response>((_res, rej) => init?.signal?.addEventListener('abort', () => rej(new DOMException('aborted', 'AbortError')))));
    const err = await make(f as unknown as typeof fetch, 20).getSession('s').catch((e) => e);
    expect(err).toBeInstanceOf(ApiError);
    expect(err).toMatchObject({ status: 0, code: 'timeout' });
    expect(f).toHaveBeenCalledTimes(3);
  });

  it('retries network errors twice, then gives up', async () => {
    const f = vi.fn(async () => { throw new TypeError('failed'); });
    const err = await make(f).getSession('s').catch((e) => e);
    expect(err).toMatchObject({ status: 0, code: 'network' });
    expect(f).toHaveBeenCalledTimes(3);
  });

  it('retries 503 and succeeds on the next try', async () => {
    const f = vi.fn().mockResolvedValueOnce(problem(503, 'internal_error')).mockResolvedValueOnce(json(200, state));
    await expect(make(f).getSession('s')).resolves.toMatchObject({ version: 3 });
    expect(f).toHaveBeenCalledTimes(2);
  });

  it.each([[409, 'version_conflict'], [422, 'invalid_answer'], [404, 'session_not_found'], [500, 'internal_error']])(
    'does not retry %i', async (status, code) => {
      const f = vi.fn(async () => problem(status, code));
      await expect(make(f).getSession('s')).rejects.toMatchObject({ status, code });
      expect(f).toHaveBeenCalledTimes(1);
    });

  it('carries the state on version_conflict', async () => {
    const f = vi.fn(async () => problem(409, 'version_conflict', { state }));
    const err = (await make(f).complete('s', 1).catch((e) => e)) as ApiError;
    expect(err.code).toBe('version_conflict');
    expect(err.state?.version).toBe(3);
  });

  it('maps a non-JSON error to code unexpected', async () => {
    const f = vi.fn(async () => new Response('<html>bad gateway</html>', { status: 418 }));
    await expect(make(f).getResult('s')).rejects.toMatchObject({ status: 418, code: 'unexpected' });
  });

  it('returns the FHIR response as raw text', async () => {
    const f = vi.fn(async () => new Response('{"resourceType":"QuestionnaireResponse"}', { status: 200, headers: { 'Content-Type': 'application/fhir+json' } }));
    const out = await make(f).getFhirResponse('s');
    expect(out).toBe('{"resourceType":"QuestionnaireResponse"}');
    expect((f.mock.calls[0] as unknown as [string])[0]).toBe('http://x/v1/sessions/s/fhir');
  });

  it('reports a FHIR request for an unfinished quiz as session_incomplete', async () => {
    const err = await make(vi.fn(async () => problem(409, 'session_incomplete'))).getFhirResponse('s').catch((e) => e);
    expect(err).toMatchObject({ status: 409, code: 'session_incomplete' });
  });
});
