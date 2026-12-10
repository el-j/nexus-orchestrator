// The web build resolves '@wailsio/runtime' to this file. The bridge only needs Call.ByName, and the package's
// index registers the whole desktop runtime (windows, events, drag, clipboard...), which cost 13 KiB gzipped.
// The specs and the type-check keep using the real package; only the production bundle is narrowed.
import * as Call from '../node_modules/@wailsio/runtime/dist/calls.js';

export { Call };
