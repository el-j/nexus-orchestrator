/** Shared fakes for the specs of the API client: a fetch mock, fake Wails bindings and a request reader. */
import { vi, beforeEach, afterEach, type Mock } from 'vitest';
import { Call } from '@wailsio/runtime';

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
    delete (window as { webkit?: unknown }).webkit;
    vi.mocked(Call.ByName).mockReset();
    localStorage.clear();
  });
  afterEach(() => {
    vi.unstubAllGlobals();
    vi.restoreAllMocks();
  });
}

/**
 * Makes the specs run inside the desktop app: the WebView channel exists and `Call.ByName` answers the
 * named `main.App` method with `behaviour`. Returns the spy that receives the method's arguments.
 */
function bind(method: string, behaviour: Mock<(...args: unknown[]) => Promise<unknown>>) {
  (window as { webkit?: unknown }).webkit = {
    messageHandlers: { external: { postMessage: vi.fn() } },
  };
  vi.mocked(Call.ByName).mockImplementation(((name: string, ...args: unknown[]) =>
    name === `main.App.${method}`
      ? behaviour(...args)
      : Promise.reject(new Error(`unbound ${name}`))) as typeof Call.ByName);
  return behaviour;
}

/** Installs a fake desktop binding that resolves to `value`, returning the spy for the named method. */
export function wails(method: string, value: Json = undefined) {
  return bind(method, vi.fn().mockResolvedValue(value));
}

/** Installs a fake desktop binding that rejects with `error`. */
export function wailsFailing(method: string, error: Error) {
  return bind(method, vi.fn().mockRejectedValue(error));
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
