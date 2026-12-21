import { describe, it, expect, vi, afterEach } from 'vitest';
import { formatDuration, formatRelativeTime, formatSessionStatus } from './missionFormat';
import type { AISession } from '../types/domain';

afterEach(() => vi.useRealTimers());

describe('formatRelativeTime', () => {
  it('says how long ago, and gives the date after a day', () => {
    vi.useFakeTimers();
    vi.setSystemTime(new Date('2026-12-15T12:00:00Z'));
    const ago = (ms: number) => new Date(Date.now() - ms).toISOString();
    expect(formatRelativeTime(ago(5_000))).toBe('just now');
    expect(formatRelativeTime(ago(5 * 60_000))).toBe('5m ago');
    expect(formatRelativeTime(ago(3 * 3_600_000))).toBe('3h ago');
    expect(formatRelativeTime(ago(2 * 86_400_000))).toBe(
      new Date(ago(2 * 86_400_000)).toLocaleDateString(),
    );
  });
});

describe('formatDuration', () => {
  it('shows milliseconds, seconds, or nothing when unknown', () => {
    expect(formatDuration(undefined)).toBe('');
    expect(formatDuration(340)).toBe('340ms');
    expect(formatDuration(1500)).toBe('1.5s');
  });
});

describe('formatSessionStatus', () => {
  const session = (status: AISession['status'], ageMs = 0): AISession =>
    ({ status, lastActivity: new Date(Date.now() - ageMs).toISOString() }) as AISession;
  it('words active, disconnected and idle sessions', () => {
    expect(formatSessionStatus(session('active'))).toBe('active');
    expect(formatSessionStatus(session('disconnected'))).toBe('disconnected');
    expect(formatSessionStatus(session('idle', 5_000))).toBe('active');
    expect(formatSessionStatus(session('idle', 5 * 60_000))).toBe('idle 5m');
  });
});
