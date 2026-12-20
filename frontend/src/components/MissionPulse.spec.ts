import { describe, it, expect } from 'vitest';
import { mount } from '@vue/test-utils';
import MissionPulse from './MissionPulse.vue';

const pulse = (o: Record<string, unknown> = {}) =>
  mount(MissionPulse, {
    props: { running: 3, queued: 2, waiting: 0, needsYou: 0, waitingUntil: null, ...o },
  });

describe('MissionPulse', () => {
  it('reads the counts out as a polite status', () => {
    const w = pulse();
    expect(w.get('[role="status"]').attributes('aria-live')).toBe('polite');
    expect(w.get('[data-testid="pulse-running"]').text()).toBe('3 running');
    expect(w.get('[data-testid="pulse-queued"]').text()).toBe('2 queued');
    expect(w.find('[data-testid="pulse-waiting"]').exists()).toBe(false);
    expect(w.get('[data-testid="pulse-needs-you"]').text()).toBe('0 need you');
  });

  it('shows waiting work with the time it resumes, or without a time', () => {
    const at = new Date(2026, 11, 15, 14, 5).toISOString();
    expect(
      pulse({ waiting: 1, waitingUntil: at }).get('[data-testid="pulse-waiting"]').text(),
    ).toBe('1 waiting (until 14:05)');
    expect(pulse({ waiting: 2 }).get('[data-testid="pulse-waiting"]').text()).toBe('2 waiting');
  });

  it('colours failures red and emits new and review', async () => {
    const w = pulse({ needsYou: 2 });
    expect(w.get('[data-testid="pulse-needs-you"] b').classes()).toContain('text-red-300');
    await w.get('[data-testid="pulse-needs-you"]').trigger('click');
    await w.get('[data-testid="new-task"]').trigger('click');
    expect(w.emitted('review')).toHaveLength(1);
    expect(w.emitted('new')).toHaveLength(1);
  });
});
