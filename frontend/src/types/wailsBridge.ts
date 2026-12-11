import type { AppBindings } from './appBindings';

/** The two native message channels a Wails WebView offers; neither exists in a normal browser tab. */
interface DesktopWindow {
  chrome?: { webview?: { postMessage?: unknown } };
  webkit?: { messageHandlers?: { external?: { postMessage?: unknown } } };
}

/** True inside the desktop app's WebView (WebView2 on Windows, WebKit on macOS and Linux). */
export function isWails(): boolean {
  const w = window as unknown as DesktopWindow;
  return !!(w.chrome?.webview?.postMessage ?? w.webkit?.messageHandlers?.external?.postMessage);
}

/** The Wails runtime is loaded on first use, so a browser tab never fetches it. */
let runtime: Promise<typeof import('@wailsio/runtime')> | undefined;

/**
 * The Go `App` methods, as the desktop app binds them (service `main.App`). Each call goes to the
 * runtime's `Call.ByName`; use it only when `isWails()` is true.
 */
export const app = new Proxy({} as AppBindings, {
  get:
    (_target, method: string) =>
    async (...args: unknown[]) => {
      runtime ??= import('@wailsio/runtime');
      const { Call } = await runtime;
      return Call.ByName(`main.App.${method}`, ...args);
    },
});
