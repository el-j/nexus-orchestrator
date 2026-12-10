import { describe, it, expect } from 'vitest';
import { mount } from '@vue/test-utils';
import ExampleList from './ExampleList.vue';

const examples = [
  { title: 'Submit a Task', request: '{"a":1}', response: '{"ok":true}' },
  { title: 'Cancel', request: '{"b":2}', response: '' },
];

describe('ExampleList', () => {
  it('lists every example with its title and request', () => {
    const w = mount(ExampleList, { props: { examples } });
    expect(w.findAll('h3').map((h) => h.text())).toEqual(['Submit a Task', 'Cancel']);
    expect(w.text()).toContain('{"a":1}');
    expect(w.text()).toContain('{"b":2}');
  });

  it('shows a response only for an example that has one', () => {
    const w = mount(ExampleList, { props: { examples } });
    expect(w.findAll('p').filter((p) => p.text() === 'Response')).toHaveLength(1);
    expect(w.text()).toContain('{"ok":true}');
  });

  it('renders nothing for no examples', () => {
    const w = mount(ExampleList, { props: { examples: [] } });
    expect(w.findAll('h3')).toHaveLength(0);
  });
});
