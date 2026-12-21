import { describe, it, expect } from 'vitest';
import { mount } from '@vue/test-utils';
import AgentsWorkingLane from './AgentsWorkingLane.vue';
import type { AISession } from '../types/domain';

const session = (o: Partial<AISession>): AISession =>
  ({
    id: 's',
    agentName: 'Copilot',
    status: 'active',
    lastActivity: new Date().toISOString(),
    ...o,
  }) as AISession;

describe('AgentsWorkingLane', () => {
  it('renders nothing without agents', () => {
    expect(
      mount(AgentsWorkingLane, { props: { sessions: [] } })
        .find('[data-testid="agents-lane"]')
        .exists(),
    ).toBe(false);
  });

  it('names each agent with its project, model and state', () => {
    const w = mount(AgentsWorkingLane, {
      props: {
        sessions: [
          session({ id: '1', projectPath: '/work/nexus', modelId: 'opus' }),
          session({
            id: '2',
            agentName: 'Cursor',
            status: 'idle',
            lastActivity: new Date(Date.now() - 5 * 60_000).toISOString(),
          }),
        ],
      },
    });
    const rows = w.findAll('li');
    expect(rows[0].text()).toBe('Copilot · nexus · opus · active');
    expect(rows[1].text()).toBe('Cursor · — · idle 5m');
    expect(rows[0].find('span').classes()).toContain('bg-emerald-400');
    expect(rows[1].find('span').classes()).toContain('bg-yellow-500');
  });
});
