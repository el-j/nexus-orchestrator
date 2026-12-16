/**
 * nexusTransport.ts — the HTTP plumbing under NexusClient: bearer token, timeout, typed errors and
 * schema-checked JSON for GET, POST, PUT and DELETE.
 */

import { z } from 'zod';

/** Thrown when the daemon does not answer in time or answers with a body the schema rejects. */
export class NexusClientError extends Error {
  constructor(
    message: string,
    readonly cause?: unknown,
  ) {
    super(message);
    this.name = 'NexusClientError';
  }
}

/** Default per-request timeout; a hung daemon must not hang the editor. */
const REQUEST_TIMEOUT_MS = 15_000;

/** Base of the daemon client: connection settings and the request helpers the endpoint methods use. */
export abstract class NexusTransport {
  /**
   * @param baseUrl REST API base URL, e.g. http://127.0.0.1:63987
   * @param mcpPort port of the companion MCP server
   * @param token   bearer token when the daemon runs with NEXUS_API_TOKEN set
   */
  constructor(
    protected baseUrl: string,
    protected mcpPort: number = 63988,
    protected token: string = '',
  ) {}

  /** fetch() with the bearer token and a timeout, so no call can hang forever. */
  protected async send(
    url: string,
    init: RequestInit = {},
    timeoutMs: number = REQUEST_TIMEOUT_MS,
  ): Promise<Response> {
    const headers: Record<string, string> = {
      ...(this.token ? { Authorization: `Bearer ${this.token}` } : {}),
      ...(init.headers as Record<string, string> | undefined),
    };
    try {
      return await fetch(url, {
        ...init,
        headers,
        signal: init.signal ?? AbortSignal.timeout(timeoutMs),
      });
    } catch (err) {
      if (err instanceof Error && (err.name === 'TimeoutError' || err.name === 'AbortError')) {
        throw new NexusClientError(
          `nexus: no response from ${url} within ${timeoutMs / 1000}s`,
          err,
        );
      }
      throw err;
    }
  }

  /** Builds the error for a non-2xx response, using the daemon's {"error": "..."} message. */
  protected async failure(what: string, resp: Response): Promise<Error> {
    const raw = (await resp.text().catch(() => '')).trim();
    let detail = raw;
    try {
      const parsed = JSON.parse(raw) as { error?: unknown };
      if (typeof parsed.error === 'string' && parsed.error) detail = parsed.error;
    } catch {
      /* not JSON: keep the raw text */
    }
    return new Error(`nexus: ${what}: HTTP ${resp.status}${detail ? ` — ${detail}` : ''}`);
  }

  protected parseResponse<T>(schema: z.ZodSchema<T>, data: unknown): T {
    const result = schema.safeParse(data);
    if (!result.success) {
      throw new NexusClientError(
        `nexus: response validation failed: ${result.error.message}`,
        result.error,
      );
    }
    return result.data;
  }

  protected async get<T>(path: string, schema?: z.ZodSchema<T>): Promise<T> {
    const resp = await this.send(`${this.baseUrl}${path}`);
    if (!resp.ok) throw await this.failure(`GET ${path}`, resp);
    const data: unknown = await resp.json();
    return schema ? this.parseResponse(schema, data) : (data as T);
  }

  protected async post<T>(path: string, payload: unknown, schema?: z.ZodSchema<T>): Promise<T> {
    const resp = await this.send(`${this.baseUrl}${path}`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(payload),
    });
    if (!resp.ok) throw await this.failure(`POST ${path}`, resp);
    const data: unknown = await resp.json();
    return schema ? this.parseResponse(schema, data) : (data as T);
  }

  protected async patch<T>(path: string, payload: unknown, schema: z.ZodSchema<T>): Promise<T> {
    const resp = await this.send(`${this.baseUrl}${path}`, {
      method: 'PATCH',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(payload),
    });
    if (!resp.ok) throw await this.failure(`PATCH ${path}`, resp);
    return this.parseResponse(schema, await resp.json());
  }

  protected async delete(path: string): Promise<void> {
    const resp = await this.send(`${this.baseUrl}${path}`, { method: 'DELETE' });
    if (!resp.ok) throw await this.failure(`DELETE ${path}`, resp);
  }

  protected async put<T>(path: string, payload: unknown, schema: z.ZodSchema<T>): Promise<T> {
    const resp = await this.send(`${this.baseUrl}${path}`, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(payload),
    });
    if (!resp.ok) throw await this.failure(`PUT ${path}`, resp);
    const data: unknown = await resp.json();
    return this.parseResponse(schema, data);
  }
}
