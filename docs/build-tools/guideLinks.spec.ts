import { describe, expect, it } from 'vitest';
import { guideLink } from './guideLinks.ts';

describe('guideLink', () => {
  const base = '/nexus-orchestrator/';
  const slugs = ['plan-files', 'streaming'];

  it('keeps absolute, scheme and in-page links', () => {
    for (const href of ['https://x.dev/a', 'mailto:a@b.c', '#section', '/abs/path']) {
      expect(guideLink(href, base, slugs)).toBe(href);
    }
  });

  it('turns a link to another guide into a page of the site, with its anchor', () => {
    expect(guideLink('plan-files.md', base, slugs)).toBe('/nexus-orchestrator/guides/plan-files/');
    expect(guideLink('streaming.md#events', base, slugs)).toBe(
      '/nexus-orchestrator/guides/streaming/#events',
    );
  });

  it('points everything else at the file in the repository', () => {
    const blob = 'https://github.com/el-j/nexus-orchestrator/blob/main';
    expect(guideLink('api-reference.md#tools', base, slugs)).toBe(
      `${blob}/docs/api-reference.md#tools`,
    );
    expect(guideLink('../vscode-extension/README.md', base, slugs)).toBe(
      `${blob}/vscode-extension/README.md`,
    );
    expect(guideLink('../../x/y.md', base, slugs)).toBe(`${blob}/x/y.md`);
    expect(guideLink('images/a.png', base, slugs)).toBe(`${blob}/docs/images/a.png`);
  });
});
