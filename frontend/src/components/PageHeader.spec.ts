import { describe, expect, it } from 'vitest';
import { mount } from '@vue/test-utils';
import PageHeader from './PageHeader.vue';

describe('PageHeader', () => {
  it('shows the title as the page heading', () => {
    const wrapper = mount(PageHeader, { props: { title: 'Agents' } });
    expect(wrapper.find('h1').text()).toBe('Agents');
  });

  it('renders the subtitle slot under the title and the actions slot beside it', () => {
    const wrapper = mount(PageHeader, {
      props: { title: 'Agents' },
      slots: { default: '3 active', actions: '<button id="go">Go</button>' },
    });
    expect(wrapper.find('p').text()).toBe('3 active');
    expect(wrapper.find('header > button#go').exists()).toBe(true);
  });

  it('works without any slots', () => {
    const wrapper = mount(PageHeader, { props: { title: 'Settings' } });
    expect(wrapper.find('p').text()).toBe('');
  });
});
