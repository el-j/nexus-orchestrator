import { describe, it, expect, vi, beforeEach, afterEach } from 'vitest';
import { exportKnowledge, purgeKnowledge, refreshKnowledge } from './wailsKnowledge';

const fetchMock = vi.fn();
const ok = (body: unknown) =>
  Promise.resolve(
    new Response(JSON.stringify(body), {
      status: 200,
      headers: { 'Content-Type': 'application/json' },
    }),
  );

beforeEach(() => {
  fetchMock.mockReset();
  vi.stubGlobal('fetch', fetchMock);
  delete (window as { go?: unknown }).go;
  localStorage.clear();
});
afterEach(() => {
  vi.unstubAllGlobals();
});

function wails(method: string, value: unknown) {
  const spy = vi.fn().mockResolvedValue(value);
  (window as { go?: unknown }).go = { main: { App: { [method]: spy } } };
  return spy;
}

describe('knowledge lifecycle', () => {
  it('exports over REST and through the desktop binding', async () => {
    fetchMock.mockImplementation(() => ok({ version: 1, count: 2, entries: [] }));
    expect((await exportKnowledge('/p x')).count).toBe(2);
    expect(fetchMock).toHaveBeenCalledWith(
      '/api/brain/export?projectPath=%2Fp%20x',
      expect.anything(),
    );
    const spy = wails('ExportKnowledge', { count: 9 });
    expect((await exportKnowledge('/p')).count).toBe(9);
    expect(spy).toHaveBeenCalledWith('/p');
  });

  it('purges over REST and through the desktop binding', async () => {
    fetchMock.mockImplementation(() => ok({ deleted: 3 }));
    expect(await purgeKnowledge({ projectPath: '/p', all: true })).toEqual({ deleted: 3 });
    const [url, init] = fetchMock.mock.calls[0];
    expect(url).toBe('/api/brain/knowledge/purge');
    expect(init.method).toBe('POST');
    expect(JSON.parse(init.body)).toEqual({ projectPath: '/p', all: true });
    const spy = wails('PurgeKnowledge', { deleted: 1 });
    await purgeKnowledge({ projectPath: '/p', kind: 'learning' });
    expect(spy).toHaveBeenCalledWith({ projectPath: '/p', kind: 'learning' });
  });

  it('refreshes over REST (live by default) and through the desktop binding', async () => {
    fetchMock.mockImplementation(() => ok({ dryRun: false, sources: [], problems: 0 }));
    await refreshKnowledge('/p');
    expect(JSON.parse(fetchMock.mock.calls[0][1].body)).toEqual({
      projectPath: '/p',
      dryRun: false,
    });
    await refreshKnowledge('/p', true);
    expect(JSON.parse(fetchMock.mock.calls[1][1].body)).toEqual({
      projectPath: '/p',
      dryRun: true,
    });
    const spy = wails('RefreshKnowledge', { dryRun: true });
    await refreshKnowledge('/p', true);
    expect(spy).toHaveBeenCalledWith('/p', true);
  });

  it('surfaces a refusal from the daemon', async () => {
    fetchMock.mockImplementation(() =>
      Promise.resolve(new Response(JSON.stringify({ error: 'set a filter' }), { status: 400 })),
    );
    await expect(purgeKnowledge({ projectPath: '/p' })).rejects.toThrow('set a filter');
  });
});
