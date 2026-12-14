import { describe, it, expect } from 'vitest';
import { ref } from 'vue';
import { useSessionPreference } from './useSessionPreference';
import type { AISession } from '../types/domain';

const s = (o: Partial<AISession>): AISession =>
  ({
    id: 'x',
    agentName: 'A',
    status: 'active',
    lastActivity: '2026-12-14T10:00:00Z',
    ...o,
  }) as AISession;

describe('useSessionPreference', () => {
  it('is the choice of the most recently active session that has one', () => {
    const sessions = ref([
      s({ id: 'old', preferredProvider: 'Ollama', lastActivity: '2026-12-14T09:00:00Z' }),
      s({
        id: 'new',
        preferredProvider: 'Claude',
        preferredModel: 'opus',
        lastActivity: '2026-12-14T11:00:00Z',
      }),
      s({ id: 'none', lastActivity: '2026-12-14T12:00:00Z' }),
    ]);
    expect(useSessionPreference(sessions).value).toEqual({ provider: 'Claude', model: 'opus' });
  });

  it('ignores disconnected sessions and is undefined when no session has a choice', () => {
    expect(
      useSessionPreference(ref([s({ status: 'disconnected', preferredProvider: 'Ollama' })])).value,
    ).toBeUndefined();
    expect(useSessionPreference(ref([s({})])).value).toBeUndefined();
    expect(useSessionPreference(ref([])).value).toBeUndefined();
  });

  it('has an empty model when the session names only a provider', () => {
    expect(useSessionPreference(ref([s({ preferredProvider: 'Ollama' })])).value).toEqual({
      provider: 'Ollama',
      model: '',
    });
  });
});
