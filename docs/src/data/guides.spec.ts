import { describe, expect, it } from 'vitest';
import { guideCatalog } from './guideCatalog';
import { guides } from './guides';

describe('guides', () => {
  it('has unique slugs and real content', () => {
    expect(new Set(guides.map((g) => g.slug)).size).toBe(guides.length);
    for (const g of guides) {
      expect(g.title, g.slug).toBeTruthy();
      expect(g.summary, g.slug).toBeTruthy();
      expect(g.page.html.length, g.slug).toBeGreaterThan(500);
      expect(g.page.toc.length, g.slug).toBeGreaterThan(0);
    }
  });
});

describe('the catalogue', () => {
  it('lists the same guides, in the same order, as the rendered pages', () => {
    expect(guides.map((g) => g.slug)).toEqual(guideCatalog.map((g) => g.slug));
  });
});
