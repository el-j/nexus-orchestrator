import { describe, it, expect } from 'vitest';
import * as api from './wails';
import { fetchMock, lastCall, reply, useWailsHarness, wails } from '../test/wailsHarness';

useWailsHarness();

describe('ingestKnowledge', () => {
  it('returns the number of ingested sections', async () => {
    fetchMock.mockImplementation(() => reply(200, { ingestedSections: 4 }));
    expect(await api.ingestKnowledge('/p', '/p/CLAUDE.md')).toBe(4);
    expect(lastCall()).toMatchObject({
      method: 'POST',
      path: '/api/brain/ingest',
      body: { projectPath: '/p', filePath: '/p/CLAUDE.md' },
    });
    const spy = wails('IngestKnowledge', 2);
    expect(await api.ingestKnowledge('/p', 'f')).toBe(2);
    expect(spy).toHaveBeenCalledWith('/p', 'f');
  });
});

describe('ingestContent', () => {
  it('posts the file content and name (a browser File has no path), returning the section count', async () => {
    fetchMock.mockImplementation(() => reply(200, { ingestedSections: 5 }));
    expect(await api.ingestContent('/p', 'notes.md', '## A\nbody')).toBe(5);
    expect(lastCall()).toMatchObject({
      method: 'POST',
      path: '/api/brain/ingest-content',
      body: { projectPath: '/p', name: 'notes.md', content: '## A\nbody' },
    });
  });

  it('uses the desktop binding inside Wails', async () => {
    const spy = wails('IngestContent', 2);
    expect(await api.ingestContent('/p', 'n', 'c')).toBe(2);
    expect(spy).toHaveBeenCalledWith('/p', 'n', 'c');
  });

  it('surfaces the daemon error (e.g. 413 content too large)', async () => {
    fetchMock.mockImplementation(() => reply(413, { error: 'content is too large' }));
    await expect(api.ingestContent('/p', 'n', 'c')).rejects.toThrow('content is too large');
  });
});

describe('searchKnowledge', () => {
  it('unwraps the {"results": [...]} envelope', async () => {
    fetchMock.mockImplementation(() => reply(200, { results: [{ heading: 'h' }] }));
    expect(await api.searchKnowledge('/p', 'a b', 3)).toEqual([{ heading: 'h' }]);
    expect(lastCall().path).toBe('/api/brain/search?projectPath=%2Fp&q=a%20b&limit=3');
  });

  it('returns an empty list for a missing or null result set', async () => {
    fetchMock.mockImplementationOnce(() => reply(200, {}));
    expect(await api.searchKnowledge('/p', 'q', 1)).toEqual([]);
    fetchMock.mockImplementationOnce(() => reply(200, { results: null }));
    expect(await api.searchKnowledge('/p', 'q', 1)).toEqual([]);
  });

  it('uses the binding in Wails', async () => {
    const spy = wails('SearchKnowledge', [{ heading: 'w' }]);
    expect(await api.searchKnowledge('/p', 'q', 5)).toEqual([{ heading: 'w' }]);
    expect(spy).toHaveBeenCalledWith('/p', 'q', 5);
  });
});

describe('initProject', () => {
  it('passes the CLAUDE.md path through', async () => {
    fetchMock.mockImplementation(() => reply(200, {}));
    await api.initProject('/p', '/p/CLAUDE.md');
    expect(lastCall().body).toEqual({ projectPath: '/p', claudeMDPath: '/p/CLAUDE.md' });
    const spy = wails('InitProject', {});
    await api.initProject('/p');
    expect(spy).toHaveBeenCalledWith('/p', '');
  });
});

describe('listKnowledge', () => {
  it('adds the kind filter only when given, and treats null as empty', async () => {
    fetchMock.mockImplementation(() => reply(200, null));
    expect(await api.listKnowledge('/p')).toEqual([]);
    expect(lastCall().path).toBe('/api/brain/knowledge?projectPath=%2Fp');
    await api.listKnowledge('/p', 'decision');
    expect(lastCall().path).toBe('/api/brain/knowledge?projectPath=%2Fp&kind=decision');
    const spy = wails('ListKnowledge', []);
    await api.listKnowledge('/p');
    expect(spy).toHaveBeenCalledWith('/p', '');
  });
});

describe('getFileMap', () => {
  it('returns filePaths, adds the focus area only when given, and tolerates null', async () => {
    fetchMock.mockImplementationOnce(() => reply(200, { filePaths: ['a.go'] }));
    expect(await api.getFileMap('/p')).toEqual(['a.go']);
    expect(lastCall().path).toBe('/api/brain/file-map?projectPath=%2Fp');
    fetchMock.mockImplementationOnce(() => reply(200, { filePaths: null }));
    expect(await api.getFileMap('/p', 'internal x')).toEqual([]);
    expect(lastCall().path).toBe('/api/brain/file-map?projectPath=%2Fp&focusArea=internal%20x');
    const spy = wails('GetFileMap', ['w.go']);
    expect(await api.getFileMap('/p')).toEqual(['w.go']);
    expect(spy).toHaveBeenCalledWith('/p', '');
  });
});

describe('Project Auto-Mode API', () => {
  it('starts, lists, and stops Auto-Mode runs', async () => {
    const run = {
      id: 'r1',
      projectPath: '/work/app',
      phase: 'syncing',
      taskIds: [],
      completedTasks: 0,
      failedTasks: 0,
      startedAt: '',
      updatedAt: '',
    };
    fetchMock.mockImplementationOnce(() => reply(201, run));
    expect(await api.startAutoMode({ projectPath: '/work/app', goal: 'ship' })).toEqual(run);
    expect(lastCall()).toMatchObject({ method: 'POST', path: '/api/auto/start' });

    fetchMock.mockImplementationOnce(() => reply(200, [run]));
    expect(await api.listAutoModeRuns('/work/app')).toEqual([run]);
    expect(lastCall()).toMatchObject({
      method: 'GET',
      path: '/api/auto?projectPath=%2Fwork%2Fapp',
    });

    fetchMock.mockImplementationOnce(() => reply(200, null));
    expect(await api.listAutoModeRuns()).toEqual([]);
    expect(lastCall()).toMatchObject({ method: 'GET', path: '/api/auto' });

    fetchMock.mockImplementationOnce(() => reply(200, { id: 'r1', stopped: true }));
    await api.stopAutoMode('r1');
    expect(lastCall()).toMatchObject({ method: 'POST', path: '/api/auto/r1/stop' });
  });
});
