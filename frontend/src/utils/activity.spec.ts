import { describe, expect, it } from 'vitest';
import { activityEmoji } from './activity';

describe('activityEmoji', () => {
  it('marks every known activity type', () => {
    expect(
      ['message', 'tool_use', 'thinking', 'file_edit', 'generation'].map(activityEmoji),
    ).toEqual(['💬', '🔧', '🧠', '📝', '✨']);
  });

  it('falls back to a bullet for an unknown type', () => {
    expect(activityEmoji('something_new')).toBe('•');
  });
});
