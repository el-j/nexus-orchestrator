import { vi, beforeEach, expect } from 'vitest';
// The desktop runtime only exists inside the app's WebView; specs program its Call.ByName through wails().
vi.mock('@wailsio/runtime', () => import('./runtimeMock'));

beforeEach(() => {
  expect.hasAssertions();
});

class MockEventSource {
  url: string;
  onmessage: ((event: MessageEvent<string>) => void) | null = null;
  onerror: ((event?: Event) => void) | null = null;

  constructor(url: string) {
    this.url = url;
  }

  close() {}
}

vi.stubGlobal('EventSource', MockEventSource);
