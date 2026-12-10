/** Stand-in for `@wailsio/runtime` in the specs: `Call.ByName` is a spy that `wails()` of the harness programs. */
import { vi } from 'vitest';

export const Call = { ByName: vi.fn() };
