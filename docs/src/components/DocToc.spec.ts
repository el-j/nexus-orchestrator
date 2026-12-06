import { describe, expect, it, vi } from 'vitest';
import { mount } from '@vue/test-utils';
import DocToc from './DocToc.vue';

vi.mock('../utils/scroll', () => ({ scrollToId: vi.fn() }));
import { scrollToId } from '../utils/scroll';

const items = [
  { id: 'a', label: 'Alpha' },
  { id: 'b', label: 'Beta', depth: 2 },
  { id: 'c', label: 'Gamma', depth: 3 },
];

describe('DocToc', () => {
  it('lists every entry as an anchor to its section', () => {
    const links = mount(DocToc, { props: { items } }).findAll('a');
    expect(links.map((a) => a.text())).toEqual(['Alpha', 'Beta', 'Gamma']);
    expect(links.map((a) => a.attributes('href'))).toEqual(['#a', '#b', '#c']);
  });

  it('styles flat, top-level and indented entries differently', () => {
    const [flat, top, sub] = mount(DocToc, { props: { items } }).findAll('a');
    expect(flat!.classes()).toContain('text-slate-500');
    expect(flat!.classes()).not.toContain('pl-3');
    expect(top!.classes()).toEqual(expect.arrayContaining(['font-semibold', 'mt-3']));
    expect(sub!.classes()).toContain('pl-3');
  });

  it('scrolls to the section instead of following the link', async () => {
    const link = mount(DocToc, { props: { items } }).findAll('a')[1]!;
    await link.trigger('click');
    expect(scrollToId).toHaveBeenCalledWith('b');
  });

  it('caps the height only when scrollable', () => {
    const plain = mount(DocToc, { props: { items } }).find('div');
    const capped = mount(DocToc, { props: { items, scrollable: true } }).find('div');
    expect(plain.classes()).not.toContain('overflow-y-auto');
    expect(capped.classes()).toContain('overflow-y-auto');
  });

  it('renders the slot above the heading', () => {
    const wrapper = mount(DocToc, {
      props: { items },
      slots: { default: '<span id="back">Back</span>' },
    });
    expect(wrapper.html().indexOf('id="back"')).toBeLessThan(
      wrapper.html().indexOf('On this page'),
    );
  });
});
