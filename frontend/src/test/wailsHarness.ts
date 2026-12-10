/** Shared fakes for the specs of the API client: a fetch mock, fake Wails bindings and a request reader. */
import { vi, beforeEach, afterEach } from 'vitest';

export type Json = unknown;
export const reply = (status: number, body?: Json) =>
  Promise.resolve(
    new Response(body === undefined || status === 204 ? null : JSON.stringify(body), {
      status,
      headers: { 'Content-Type': 'application/json' },
    }),
  );

export const fetchMock = vi.fn();

/** Registers the hooks that give every test a fresh fetch mock, no Wails bindings and empty storage. */
export function useWailsHarness(): void {
  beforeEach(() => {
    fetchMock.mockReset();
    vi.stubGlobal('fetch', fetchMock);
    delete (window as { go?: unknown }).go;
    localStorage.clear();
  });
  afterEach(() => {
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
  });
}

/** Installs fake Wails bindings that resolve to `value`, returning the spy for the named method. */
export function wails(method: string, value: Json = undefined) {
  const spy = vi.fn().mockResolvedValue(value);
  (window as { go?: unknown }).go = { main: { App: { [method]: spy } } };
  return spy;
}
export const lastCall = () => {
  const calls = fetchMock.mock.calls;
  const [path, init] = calls[calls.length - 1];
  return {
    path: path as string,
    method: (init?.method ?? 'GET') as string,
    body: init?.body ? JSON.parse(init.body) : undefined,
    init,
  };
};
