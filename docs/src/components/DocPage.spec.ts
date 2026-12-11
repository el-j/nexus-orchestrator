import { mount } from '@vue/test-utils';
import { describe, expect, it } from 'vitest';
import DocPage from './DocPage.vue';

const toc = [{ id: 'a', label: 'Alpha' }];

describe('DocPage', () => {
  it('puts the contents beside the page and spaces the blocks when asked', () => {
    const w = mount(DocPage, {
      props: { toc, spaced: true },
      slots: { default: '<p id="body">hello</p>', toc: '<i id="extra">x</i>' },
    });
    expect(w.text()).toContain('Alpha');
    expect(w.find('main #body').exists()).toBe(true);
    expect(w.find('#extra').exists()).toBe(true);
    expect(w.find('main').classes()).toContain('space-y-16');
  });

  it('adds no gap by default', () => {
    const w = mount(DocPage, { props: { toc } });
    expect(w.find('main').classes()).not.toContain('space-y-16');
  });
});
