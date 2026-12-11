import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest';
import { NexusClient, CONTRACT_VERSION } from './nexusClient';

describe('NexusClient.getCapabilities', () => {
  const originalFetch = globalThis.fetch;
  let client: NexusClient;
  const report = {
    service: 'nexusOrchestrator',
    build: { version: '0.16.0', commit: 'abc', buildDate: 'today' },
    apiVersion: '1.0.0',
    auth: { active: 'none', modes: ['none', 'bearer'] },
    capabilities: [{ name: 'event-replay', supported: true, detail: 'replay' }],
  };
  const answer = (status: number, body: unknown) => {
    globalThis.fetch = vi.fn().mockResolvedValue({
      ok: status < 400,
      status,
      json: async () => body,
      text: async () => JSON.stringify(body),
    } as Response);
  };
  const requested = () => String((globalThis.fetch as ReturnType<typeof vi.fn>).mock.calls[0][0]);
  beforeEach(() => {
    client = new NexusClient('http://127.0.0.1:63987', 63988);
  });
  afterEach(() => {
    globalThis.fetch = originalFetch;
  });

  it("announces this build's contract version by default", async () => {
    answer(200, { ...report, compatibility: { clientContract: '1.0.0', compatible: true } });
    const got = await client.getCapabilities();
    expect(requested()).toBe(
      `http://127.0.0.1:63987/api/capabilities?clientContract=${CONTRACT_VERSION}`,
    );
    expect(got.apiVersion).toBe('1.0.0');
    expect(got.compatibility?.compatible).toBe(true);
  });

  it('skips the check for an empty version and fills a missing build', async () => {
    answer(200, { ...report, build: {} });
    const got = await client.getCapabilities('');
    expect(requested()).toBe('http://127.0.0.1:63987/api/capabilities');
    expect(got.build).toMatchObject({ version: '', commit: '', buildDate: '' });
  });

  it('rejects a reply that is not a capability report and a daemon without it', async () => {
    answer(200, []);
    await expect(client.getCapabilities()).rejects.toThrow();
    answer(404, { error: 'not found' });
    await expect(client.getCapabilities()).rejects.toThrow();
  });
});
