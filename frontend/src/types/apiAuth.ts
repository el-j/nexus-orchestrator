/** The HTTP API bearer token the browser and desktop clients send to the daemon. */

const API_TOKEN_KEY = 'nexus:apiToken';

/** Reads the saved HTTP API bearer token from localStorage. */
export function getApiToken(): string {
  return localStorage.getItem(API_TOKEN_KEY) ?? '';
}

/** Saves or clears the HTTP API bearer token in localStorage. */
export function setApiToken(token: string): void {
  const trimmed = token.trim();
  if (trimmed) localStorage.setItem(API_TOKEN_KEY, trimmed);
  else localStorage.removeItem(API_TOKEN_KEY);
}

/** Builds request headers with Authorization: Bearer <token> when an API token is stored. */
export function authHeaders(extra?: Record<string, string>): Record<string, string> {
  const token = getApiToken();
  const headers: Record<string, string> = { ...(extra ?? {}) };
  if (token) headers.Authorization = `Bearer ${token}`;
  return headers;
}
