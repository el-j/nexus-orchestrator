import { describe, expect, it, vi } from 'vitest';
import { Call } from '@wailsio/runtime';
import { app, isWails } from './wailsBridge';
import { useWailsHarness, wails } from '../test/wailsHarness';

useWailsHarness();

describe('isWails', () => {
  it('is false in a normal browser tab', () => {
    expect(isWails()).toBe(false);
  });

  it('is true in the WebView of macOS and Linux (WebKit)', () => {
    wails('Anything');
    expect(isWails()).toBe(true);
  });

  it('is true in the WebView of Windows (WebView2)', () => {
    vi.stubGlobal('chrome', { webview: { postMessage: vi.fn() } });
    expect(isWails()).toBe(true);
  });
});

describe('app', () => {
  it('calls a Go method by its service name, passing the arguments through', async () => {
    const spy = wails('GetTask', { id: 't1' });
    expect(await app.GetTask('t1')).toEqual({ id: 't1' });
    expect(Call.ByName).toHaveBeenCalledWith('main.App.GetTask', 't1');
    expect(spy).toHaveBeenCalledWith('t1');
  });

  it('rejects when the Go method fails', async () => {
    wails('Other');
    await expect(app.GetTask('t1')).rejects.toThrow('unbound main.App.GetTask');
  });
});
