import { describe, it, expect } from 'vitest';
import { clockTime, formatElapsed, formatSpan } from './missionTime';

describe('formatElapsed', () => {
  it('shows minutes and seconds, and hours past an hour', () => {
    expect(formatElapsed(0)).toBe('00:00');
    expect(formatElapsed(760_000)).toBe('12:40');
    expect(formatElapsed(3_725_000)).toBe('1:02:05');
    expect(formatElapsed(-5000)).toBe('00:00');
  });
});

describe('formatSpan', () => {
  it('reads a span in words', () => {
    expect(formatSpan(12_000)).toBe('12s');
    expect(formatSpan(252_000)).toBe('4m 12s');
    expect(formatSpan(240_000)).toBe('4m');
    expect(formatSpan(38 * 60_000 + 20_000)).toBe('38m');
    expect(formatSpan(2 * 3600_000)).toBe('2h');
    expect(formatSpan(2 * 3600_000 + 5 * 60_000)).toBe('2h 5m');
    expect(formatSpan(-1)).toBe('0s');
  });
});

describe('clockTime', () => {
  it('shows the local hour and minute with leading zeros', () => {
    expect(clockTime(new Date(2026, 11, 15, 4, 5, 9).toISOString())).toBe('04:05');
    expect(clockTime(new Date(2026, 11, 15, 14, 35).toISOString())).toBe('14:35');
  });
});
