import { authHeaders } from './apiAuth';
import { app, isWails } from './wailsBridge';

// Safe wrappers that fall back gracefully when not in Wails (browser dev mode)
export { isWails };

/**
 * Calls the daemon's REST API (browser dev mode) and returns the parsed JSON body.
 * A non-2xx response throws an Error carrying the server's `{"error": "..."}`
 * message (or `HTTP <status>`), so callers can never mistake a 429/422/500 for
 * success. An empty body (204) yields undefined.
 */
export async function request<T = void>(method: string, path: string, body?: unknown): Promise<T> {
  const url = isWails() && path.startsWith('/') ? `${await getServerAddr()}${path}` : path;
  const headers = authHeaders(
    body === undefined ? undefined : { 'Content-Type': 'application/json' },
  );
  const r = await fetch(url, {
    method,
    ...(Object.keys(headers).length > 0 ? { headers } : {}),
    ...(body === undefined ? {} : { body: JSON.stringify(body) }),
  });
  if (!r.ok) {
    let detail = `HTTP ${r.status}`;
    try {
      const data = (await r.json()) as { error?: unknown };
      if (typeof data.error === 'string' && data.error) detail = data.error;
    } catch {
      /* body was not JSON: keep the status line */
    }
    throw new Error(detail);
  }
  const text = await r.text();
  return (text ? JSON.parse(text) : undefined) as T;
}

/** URL-encodes one path or query component. */
export const q = encodeURIComponent;

/** Outcome of promoting a draft: `promoted` is false (with a `warning`) when it stayed in the backlog. */
export interface PromoteResult {
  promoted: boolean;
  warning?: string;
}

/** Returns the base HTTP URL of the embedded API server (e.g. http://127.0.0.1:63987). */
export async function getServerAddr(): Promise<string> {
  if (isWails()) {
    try {
      return await app.GetServerAddr();
    } catch {
      // Older binary or binding not yet available — fall back to the default embedded address.
      return 'http://127.0.0.1:63987';
    }
  }
  // Served by the daemon itself (it puts a <base href> into index.html): its own origin, whatever
  // host and port it was started on. Otherwise browser dev mode: VITE_SERVER_URL or the default.
  if (document.querySelector('base')) return window.location.origin;
  return import.meta.env.VITE_SERVER_URL ?? 'http://127.0.0.1:63987';
}
